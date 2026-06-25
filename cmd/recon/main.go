package main

import (
	"log"

	"recon/config"
)

func main() {
	config.ConnectDB()
	db := config.DB

	log.Println("=== Starting reconciliation ===")

	// clear previous results
	if err := db.Exec("TRUNCATE TABLE recon_results RESTART IDENTITY").Error; err != nil {
		log.Fatal("truncate:", err)
	}

	// 1. matched: transid + date + amount semua cocok
	log.Println("Step 1: matching open_items vs mpay_transactions...")
	matched := db.Exec(`
		INSERT INTO recon_results
			(transid, open_item_id, mpay_transaction_id, open_item_amount, mpay_amount, amount_diff, status, doc_date, payment_date)
		SELECT
			oi.transid,
			oi.openitemid,
			mt.id,
			oi.docamt,
			mt.amount,
			0,
			'matched',
			oi.postdate,
			mt.payment_date
		FROM open_items oi
		JOIN mpay_transactions mt
			ON  oi.transid       = mt.m_pay_reference_no
			AND (oi.postdate AT TIME ZONE 'Asia/Jakarta')::date = (mt.payment_date AT TIME ZONE 'Asia/Jakarta')::date
			AND oi.docamt        = mt.amount
		WHERE mt.deleted_at IS NULL
	`)
	if matched.Error != nil {
		log.Fatal("step 1:", matched.Error)
	}
	log.Printf("Step 1 done: %d rows", matched.RowsAffected)

	// 2. missing in mpay (ada di open_items tapi tidak ada di mpay by transid+date+amount)
	log.Println("Step 2: finding records missing in mpay...")
	missingMpay := db.Exec(`
		INSERT INTO recon_results
			(transid, open_item_id, open_item_amount, status, doc_date)
		SELECT
			oi.transid,
			oi.openitemid,
			oi.docamt,
			'missing_in_mpay',
			oi.postdate
		FROM open_items oi
		LEFT JOIN mpay_transactions mt
			ON  oi.transid        = mt.m_pay_reference_no
			AND (oi.postdate AT TIME ZONE 'Asia/Jakarta')::date = (mt.payment_date AT TIME ZONE 'Asia/Jakarta')::date
			AND oi.docamt         = mt.amount
			AND mt.deleted_at IS NULL
		WHERE mt.id IS NULL
	`)
	if missingMpay.Error != nil {
		log.Fatal("step 2:", missingMpay.Error)
	}
	log.Printf("Step 2 done: %d rows", missingMpay.RowsAffected)

	// 3. missing in open_items (ada di mpay tapi tidak ada di open_items by transid+date+amount)
	log.Println("Step 3: finding records missing in open_items...")
	missingOI := db.Exec(`
		INSERT INTO recon_results
			(transid, mpay_transaction_id, mpay_amount, status, payment_date)
		SELECT
			mt.m_pay_reference_no,
			mt.id,
			mt.amount,
			'missing_in_openitem',
			mt.payment_date
		FROM mpay_transactions mt
		LEFT JOIN open_items oi
			ON  mt.m_pay_reference_no = oi.transid
			AND DATE(mt.payment_date)  = DATE(oi.postdate)
			AND mt.amount              = oi.docamt
		WHERE oi.openitemid IS NULL
		  AND mt.deleted_at IS NULL
	`)
	if missingOI.Error != nil {
		log.Fatal("step 3:", missingOI.Error)
	}
	log.Printf("Step 3 done: %d rows", missingOI.RowsAffected)

	// summary
	log.Println("=== Reconciliation Summary ===")
	rows, err := db.Raw(`
		SELECT status, COUNT(*) as count, COALESCE(SUM(open_item_amount), SUM(mpay_amount)) as total_amount
		FROM recon_results
		GROUP BY status
		ORDER BY status
	`).Rows()
	if err != nil {
		log.Fatal("summary:", err)
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int64
		var totalAmount float64
		rows.Scan(&status, &count, &totalAmount)
		log.Printf("  %-25s: %6d records  |  RM %.2f", status, count, totalAmount)
	}

	log.Println("=== Done ===")
}
