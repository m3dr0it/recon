package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"recon/config"
	"recon/models"

	"gorm.io/gorm/clause"
)

const batchSize = 500

func main() {
	config.ConnectDB()

	log.Println("=== Seeding open_items from CSV ===")
	if err := seedOpenItems(); err != nil {
		log.Fatal("open_items failed:", err)
	}

	log.Println("=== Seeding mpay_transactions from CSV ===")
	if err := seedMpayTransactions(); err != nil {
		log.Fatal("mpay_transactions failed:", err)
	}

	log.Println("=== Seed complete ===")
}

// ── Open Items ───────────────────────────────────────────────────────────────

func seedOpenItems() error {
	path := filepath.Join("data", "openitem.csv")
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.LazyQuotes = true

	if _, err := r.Read(); err != nil { // skip header
		return err
	}

	db := config.DB

	var batch []models.OpenItem
	total, skipped := 0, 0

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("csv read error: %v", err)
			continue
		}

		item, err := parseOpenItemRow(rec)
		if err != nil {
			skipped++
			continue
		}
		batch = append(batch, item)

		if len(batch) >= batchSize {
			if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
				return err
			}
			total += len(batch)
			log.Printf("open_items: %d inserted...", total)
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
			return err
		}
		total += len(batch)
	}

	log.Printf("open_items done: %d inserted, %d skipped", total, skipped)
	return nil
}

func parseOpenItemRow(r []string) (models.OpenItem, error) {
	if len(r) < 23 {
		return models.OpenItem{}, fmt.Errorf("short row: %d cols", len(r))
	}

	openItemID, err := strconv.ParseInt(trim(r[0]), 10, 64)
	if err != nil {
		return models.OpenItem{}, fmt.Errorf("bad openitemid: %v", err)
	}

	docDate, _ := parseCSVTime(r[7])
	docTime, _ := strconv.Atoi(trim(r[8]))
	creDate, _ := parseCSVTime(r[10])
	lastUpd, _ := strconv.ParseInt(trim(r[11]), 10, 64)
	docAmt, _ := strconv.ParseFloat(trim(r[13]), 64)
	postDate, _ := parseCSVTime(r[14])

	item := models.OpenItem{
		OpenItemID: openItemID,
		CustID:     trim(r[1]),
		CouncilID:  trim(r[2]),
		DocType:    trim(r[6]),
		DocDate:    docDate,
		DocTime:    docTime,
		DrCr:       trim(r[9]),
		CreDate:    creDate,
		LastUpd:    lastUpd,
		LastUsr:    trim(r[12]),
		DocAmt:     docAmt,
		PostDate:   postDate,
		Channel:    trim(r[15]),
	}

	setStr(&item.ParkingID, r[3])
	setStr(&item.TransID, r[4])
	setStr(&item.ReloadID, r[5])
	setStr(&item.FromType, r[16])
	setStr(&item.SubCouncilID, r[20])
	setStr(&item.RefNum, r[21])
	setStr(&item.Flag, r[22])
	setFloat(&item.GstAmt, r[17])
	setFloat(&item.GstRate, r[18])
	setFloat(&item.ConvFee, r[19])

	return item, nil
}

// ── MPay Transactions ────────────────────────────────────────────────────────

func seedMpayTransactions() error {
	path := filepath.Join("data", "mpay_combined.csv")
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.LazyQuotes = true

	if _, err := r.Read(); err != nil { // skip header
		return err
	}

	db := config.DB
	var batch []models.MpayTransaction
	total, skipped := 0, 0

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("csv read error: %v", err)
			continue
		}

		tx, err := parseMpayRow(rec)
		if err != nil {
			skipped++
			continue
		}
		batch = append(batch, tx)

		if len(batch) >= batchSize {
			if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
				return err
			}
			total += len(batch)
			log.Printf("mpay_transactions: %d inserted...", total)
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
			return err
		}
		total += len(batch)
	}

	log.Printf("mpay_transactions done: %d inserted, %d skipped", total, skipped)
	return nil
}

func parseMpayRow(r []string) (models.MpayTransaction, error) {
	// transaction_type,payment_type,billing_name,invoice_no,approval_code,
	// payment_status,payment_date,currency,amount,mpay_reference_no
	if len(r) < 10 {
		return models.MpayTransaction{}, fmt.Errorf("short row: %d cols", len(r))
	}

	invoiceNo := trim(r[3])
	if invoiceNo == "" {
		return models.MpayTransaction{}, fmt.Errorf("empty invoice_no")
	}

	paymentDate, _ := parseXLSTime(r[6])
	amount, _ := strconv.ParseFloat(trim(r[8]), 64)

	return models.MpayTransaction{
		TransactionType: trim(r[0]),
		PaymentType:     trim(r[1]),
		BillingName:     trim(r[2]),
		InvoiceNo:       invoiceNo,
		ApprovalCode:    trim(r[4]),
		PaymentStatus:   trim(r[5]),
		PaymentDate:     paymentDate,
		Currency:        trim(r[7]),
		Amount:          amount,
		MPayReferenceNo: trim(r[9]),
	}, nil
}

// ── Helpers ──────────────────────────────────────────────────────────────────

func trim(s string) string { return strings.TrimSpace(s) }

func setStr(ptr **string, s string) {
	v := strings.TrimSpace(s)
	if v != "" {
		*ptr = &v
	}
}

func setFloat(ptr **float64, s string) {
	v := strings.TrimSpace(s)
	if v == "" {
		return
	}
	f, err := strconv.ParseFloat(v, 64)
	if err == nil {
		*ptr = &f
	}
}

func parseCSVTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse time %q", s)
}

func parseXLSTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	// format from XLS: "2026-04-01 11:55 PM"
	return time.Parse("2006-01-02 03:04 PM", s)
}
