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

// MYT = Malaysia Time (UTC+8)
var myt = time.FixedZone("MYT", 8*60*60)

func main() {
	config.ConnectDB()
	log.Println("=== Seeding ipay_payments ===")

	path := filepath.Join("data", "ipay", "ipay_payments.csv")
	f, err := os.Open(path)
	if err != nil {
		log.Fatal("open file:", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.LazyQuotes = true
	if _, err := r.Read(); err != nil { // skip header
		log.Fatal("skip header:", err)
	}

	db := config.DB
	var batch []models.IpayPayment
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

		payment, err := parseRow(rec)
		if err != nil {
			skipped++
			if skipped <= 10 {
				log.Printf("skip row: %v", err)
			}
			continue
		}
		batch = append(batch, payment)

		if len(batch) >= batchSize {
			if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
				log.Fatal("insert batch:", err)
			}
			total += len(batch)
			log.Printf("ipay_payments: %d inserted...", total)
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
			log.Fatal("insert last batch:", err)
		}
		total += len(batch)
	}

	log.Printf("=== Done: %d inserted, %d skipped ===", total, skipped)
}

func parseRow(r []string) (models.IpayPayment, error) {
	// CSV columns:
	// 0: date, 1: trans_id, 2: merchant_ref_no, 3: merchant_code,
	// 4: merchant_name, 5: payment_method, 6: payment_category,
	// 7: card_type, 8: user_name, 9: prod_desc, 10: remark,
	// 11: terminal_id, 12: original_currency, 13: forex_rate,
	// 14: original_amount, 15: amount, 16: discount, 17: finance,
	// 18: gst, 19: commission, 20: total, 21: status, 22: payment_notice
	if len(r) < 22 {
		return models.IpayPayment{}, fmt.Errorf("short row: %d cols", len(r))
	}

	transID := trim(r[1])
	if transID == "" {
		return models.IpayPayment{}, fmt.Errorf("empty trans_id")
	}

	paymentDate, _ := parseIpayTime(r[0])
	originalAmount, _ := strconv.ParseFloat(trim(r[14]), 64)
	amount, _ := strconv.ParseFloat(trim(r[15]), 64)
	discount, _ := strconv.ParseFloat(trim(r[16]), 64)
	finance, _ := strconv.ParseFloat(trim(r[17]), 64)
	gst, _ := strconv.ParseFloat(trim(r[18]), 64)
	commission, _ := strconv.ParseFloat(trim(r[19]), 64)
	total, _ := strconv.ParseFloat(trim(r[20]), 64)

	payment := models.IpayPayment{
		PaymentDate:      paymentDate,
		TransID:          transID,
		MerchantRefNo:    trim(r[2]),
		MerchantCode:     trim(r[3]),
		MerchantName:     trim(r[4]),
		PaymentMethod:    trim(r[5]),
		PaymentCategory:  trim(r[6]),
		CardType:         trim(r[7]),
		UserName:         trim(r[8]),
		ProdDesc:         trim(r[9]),
		Remark:           trim(r[10]),
		TerminalID:       trim(r[11]),
		OriginalCurrency: trim(r[12]),
		OriginalAmount:   originalAmount,
		Amount:           amount,
		Discount:         discount,
		Finance:          finance,
		GST:              gst,
		Commission:       commission,
		Total:            total,
		Status:           trim(r[21]),
	}

	// forex_rate is nullable
	setFloat(&payment.ForexRate, r[13])

	// payment_notice (optional col 22)
	if len(r) > 22 {
		payment.PaymentNotice = trim(r[22])
	}

	return payment, nil
}

func trim(s string) string { return strings.TrimSpace(s) }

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

func parseIpayTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}

	// iPay88 date formats from XLSX export:
	// "4-5-2026 12:00:52 AM"  (d-M-yyyy h:mm:ss tt)
	// "04-05-2026 12:00:52 AM"
	for _, layout := range []string{
		"2-1-2006 3:04:05 PM",
		"2-1-2006 03:04:05 PM",
		"02-01-2006 3:04:05 PM",
		"02-01-2006 03:04:05 PM",
		"2006-01-02 3:04:05 PM",
		"2006-01-02 03:04:05 PM",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.ParseInLocation(layout, s, myt); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse ipay time %q", s)
}
