package main

import (
	"encoding/csv"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"recon/config"
	"recon/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const batchSize = 500

func main() {
	config.ConnectDB()
	log.Println("=== Seeding mpay_transactions ===")

	csvPath := filepath.Join("data", "MPAY APRIL 2026", "merged.csv")
	f, err := os.Open(csvPath)
	if err != nil {
		log.Fatalf("open %s: %v", csvPath, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.LazyQuotes = true
	r.TrimLeadingSpace = true

	// skip header
	if _, err := r.Read(); err != nil {
		log.Fatal("read header:", err)
	}

	db := config.DB
	var batch []models.MpayTransaction
	total := 0

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("csv read error: %v", err)
			continue
		}

		tx, blank := parseRow(rec)
		if blank {
			continue
		}

		batch = append(batch, tx)
		if len(batch) >= batchSize {
			total += flush(db, batch)
			log.Printf("mpay_transactions: %d inserted...", total)
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		total += flush(db, batch)
	}

	log.Printf("=== Done: %d inserted ===", total)
}

func flush(db *gorm.DB, batch []models.MpayTransaction) int {
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
		log.Printf("batch insert failed: %v", err)
		for _, tx := range batch {
			log.Printf("  record: %+v", tx)
		}
		return 0
	}
	return len(batch)
}

// parseRow maps CSV columns (0-based) to MpayTransaction.
// Returns blank=true when all key fields are empty.
func parseRow(r []string) (tx models.MpayTransaction, blank bool) {
	col := func(i int) string {
		if i >= len(r) {
			return ""
		}
		return strings.TrimSpace(r[i])
	}

	// 0: Transaction Type  1: Payment Type   2: Billing Name
	// 3: Invoice No        4: Approval Code  5: Payment Status
	// 6: Payment Date      7: Currency       8: Amount
	// 9: M-Pay Reference No

	invoiceNo := col(3)
	dateStr := col(6)
	amountStr := col(8)

	if invoiceNo == "" && dateStr == "" && amountStr == "" {
		return models.MpayTransaction{}, true
	}

	paymentDate, _ := parseMpayTime(dateStr)
	amount := parseAmount(amountStr)

	return models.MpayTransaction{
		TransactionType: col(0),
		PaymentType:     col(1),
		BillingName:     col(2),
		InvoiceNo:       invoiceNo,
		ApprovalCode:    col(4),
		PaymentStatus:   col(5),
		PaymentDate:     paymentDate,
		Currency:        col(7),
		Amount:          amount,
		MPayReferenceNo: col(9),
	}, false
}

func parseAmount(s string) float64 {
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		log.Printf("WARN cannot parse amount %q", s)
		return 0
	}
	return math.Round(f*100) / 100
}

func parseMpayTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}

	for _, layout := range []string{
		"2006-01-02 3:04 PM",
		"2006-01-02 3:04:05 PM",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"02/01/2006 3:04 PM",
		"02/01/2006 3:04:05 PM",
		"2/1/2006 3:04 PM",
		"2/1/2006 3:04:05 PM",
		"02/01/2006 15:04:05",
		"2/1/2006 15:04:05",
		"02-01-2006 15:04:05",
		"2-1-2006 15:04:05",
		"02/01/2006",
		"2/1/2006",
		"2006-01-02",
	} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			return t, nil
		}
	}

	return time.Time{}, nil
}
