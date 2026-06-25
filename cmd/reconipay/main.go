// Command reconipay reconciles two CSV files inside a single data folder.
//
// Usage:
//
//	go run ./cmd/reconipay <folder>
//
// where <folder> is a folder name under data/ (or a full path), e.g.:
//
//	go run ./cmd/reconipay 050626_IPAY
//
// The folder must contain:
//
//	openitem.csv   - the internal open-items export
//	<pg>.csv       - the payment-gateway export, where <pg> is the suffix
//	                 after the last "_" in the folder name, lowercased.
//	                 e.g. "050626_IPAY" -> "ipay.csv"
//
// Matching is done on two fields only:
//
//	transid  : open_items.transid   == <pg>.trans_id
//	date     : open_items.docdate   == <pg> transaction date  (calendar day)
//
// No database is involved. Results (match/unmatch counts + the transids of
// every unmatched row) are written to recon.log inside the same folder and
// printed to the screen.
package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// record is one reconciled row reduced to its match key.
type record struct {
	transid   string
	dateRaw   string
	dateKey   string // normalized YYYY-MM-DD (or raw if unparseable)
	amountRaw string
	amount    float64
	ref       string // payment-gateway merchant ref no (pg side only)
}

func (r record) key() string { return r.transid + "|" + r.dateKey }

// column-name candidates (lowercased, trimmed) used to locate each field.
var (
	openitemTransIDCols = []string{"transid", "trans_id", "trans id"}
	openitemDateCols    = []string{"docdate", "doc_date", "doc date"}
	openitemAmountCols  = []string{"docamt", "doc_amt", "doc amt", "amount", "amt"}

	pgTransIDCols = []string{"trans_id", "transid", "trans id", "mpay reference no", "mpay_reference_no", "m-pay reference no", "reference no", "ref no"}
	pgDateCols    = []string{"date", "transdate", "trans date", "payment date", "payment_date", "paymentdate"}
	pgAmountCols  = []string{"amount", "amt", "total"}
	pgRefCols     = []string{"merchant refno", "merchant ref no", "merchant_ref_no", "merchantrefno", "merchant ref"}
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: reconipay <folder>   (e.g. 050626_IPAY)")
		os.Exit(2)
	}

	folder := resolveFolder(os.Args[1])
	pg := pgName(filepath.Base(folder))

	openitemPath := filepath.Join(folder, "openitem.csv")
	pgPath := filepath.Join(folder, pg+".csv")

	oiRecords, err := readRecords(openitemPath, openitemTransIDCols, openitemDateCols, openitemAmountCols, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", openitemPath, err)
		os.Exit(1)
	}
	pgRecords, err := readRecords(pgPath, pgTransIDCols, pgDateCols, pgAmountCols, pgRefCols)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", pgPath, err)
		os.Exit(1)
	}

	report := reconcile(filepath.Base(folder), pg, oiRecords, pgRecords)

	// write to log file in the folder
	logPath := filepath.Join(folder, "recon.log")
	if err := os.WriteFile(logPath, []byte(report), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", logPath, err)
		os.Exit(1)
	}

	// and to the screen
	fmt.Print(report)
	fmt.Printf("\nLog ditulis ke: %s\n", logPath)
}

// resolveFolder returns the given path if it exists, otherwise tries it under data/.
func resolveFolder(arg string) string {
	if fi, err := os.Stat(arg); err == nil && fi.IsDir() {
		return arg
	}
	return filepath.Join("data", arg)
}

// pgName derives the payment-gateway file stem from the folder name suffix.
// "050626_IPAY" -> "ipay". Falls back to "ipay" if there is no suffix.
func pgName(folder string) string {
	if i := strings.LastIndex(folder, "_"); i >= 0 && i < len(folder)-1 {
		return strings.ToLower(folder[i+1:])
	}
	return "ipay"
}

// reconcile builds the human-readable report.
func reconcile(folder, pg string, oi, pgRows []record) string {
	oiKeys := make(map[string]bool, len(oi))
	for _, r := range oi {
		oiKeys[r.key()] = true
	}
	pgKeys := make(map[string]bool, len(pgRows))
	for _, r := range pgRows {
		pgKeys[r.key()] = true
	}

	var matched int
	var matchedAmount float64
	var unmatchedPG []record
	for _, r := range pgRows {
		if oiKeys[r.key()] {
			matched++
			matchedAmount += r.amount
		} else {
			unmatchedPG = append(unmatchedPG, r)
		}
	}

	var unmatchedOI []record
	for _, r := range oi {
		if !pgKeys[r.key()] {
			unmatchedOI = append(unmatchedOI, r)
		}
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, "=== RECON %s ===\n", folder)
	fmt.Fprintf(&b, "Waktu          : %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "openitem.csv   : %d baris\n", len(oi))
	fmt.Fprintf(&b, "%-15s: %d baris\n", pg+".csv", len(pgRows))
	fmt.Fprintln(&b)
	fmt.Fprintf(&b, "MATCHED                 : %d  |  amount %.2f\n", matched, matchedAmount)
	fmt.Fprintf(&b, "UNMATCHED di %-10s : %d  |  amount %.2f  (ada di %s, tidak ada di openitem)\n", pg, len(unmatchedPG), sumAmount(unmatchedPG), pg)
	fmt.Fprintf(&b, "UNMATCHED di openitem   : %d  |  amount %.2f  (ada di openitem, tidak ada di %s)\n", len(unmatchedOI), sumAmount(unmatchedOI), pg)

	writeList(&b, fmt.Sprintf("UNMATCHED di %s (transid | merchant_ref | date | amount)", pg), unmatchedPG, true)
	writeList(&b, "UNMATCHED di openitem (transid | date | amount)", unmatchedOI, false)

	return b.String()
}

func sumAmount(recs []record) float64 {
	var total float64
	for _, r := range recs {
		total += r.amount
	}
	return total
}

func writeList(b *bytes.Buffer, title string, recs []record, showRef bool) {
	fmt.Fprintf(b, "\n--- %s ---\n", title)
	if len(recs) == 0 {
		fmt.Fprintln(b, "(tidak ada)")
		return
	}
	for _, r := range recs {
		if showRef {
			fmt.Fprintf(b, "%s | %s | %s | %.2f\n", r.transid, r.ref, r.dateRaw, r.amount)
		} else {
			fmt.Fprintf(b, "%s | %s | %.2f\n", r.transid, r.dateRaw, r.amount)
		}
	}
}

// readRecords reads a CSV file and extracts the transid + date columns,
// located by header name (case-insensitive).
func readRecords(path string, transidCols, dateCols, amountCols, refCols []string) ([]record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.LazyQuotes = true
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1 // tolerate ragged rows

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	idxTransID, ok := findCol(header, transidCols)
	if !ok {
		return nil, fmt.Errorf("kolom transid tidak ketemu (cari salah satu dari: %s)", strings.Join(transidCols, ", "))
	}
	idxDate, ok := findCol(header, dateCols)
	if !ok {
		return nil, fmt.Errorf("kolom tanggal tidak ketemu (cari salah satu dari: %s)", strings.Join(dateCols, ", "))
	}
	idxAmount, ok := findCol(header, amountCols) // optional
	if !ok {
		idxAmount = -1
	}
	idxRef, ok := findCol(header, refCols) // optional
	if !ok {
		idxRef = -1
	}

	var out []record
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		transid := col(row, idxTransID)
		dateRaw := col(row, idxDate)
		if transid == "" && dateRaw == "" {
			continue
		}

		amountRaw := col(row, idxAmount)
		out = append(out, record{
			transid:   transid,
			dateRaw:   dateRaw,
			dateKey:   dateKey(dateRaw),
			amountRaw: amountRaw,
			amount:    parseAmount(amountRaw),
			ref:       col(row, idxRef),
		})
	}
	return out, nil
}

func parseAmount(s string) float64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

// parenGroup matches a "(...)" group, e.g. the trailing " ()" / " (RM)"
// noise that the iPay88 export adds to headers like "Amount ()".
var parenGroup = regexp.MustCompile(`\([^)]*\)`)

// normalizeHeader lowercases a header and strips parenthetical groups so
// that "Amount ()" -> "amount" while "Original Amount" stays distinct.
func normalizeHeader(h string) string {
	h = parenGroup.ReplaceAllString(h, "")
	return strings.Join(strings.Fields(strings.ToLower(h)), " ")
}

func findCol(header []string, candidates []string) (int, bool) {
	for i, h := range header {
		hn := normalizeHeader(h)
		for _, c := range candidates {
			if hn == c {
				return i, true
			}
		}
	}
	return 0, false
}

func col(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

var dateLayouts = []string{
	"2006-01-02 15:04:05.999",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
	"2-1-2006 3:04:05 PM",
	"02-01-2006 3:04:05 PM",
	"2-1-2006 03:04:05 PM",
	"02-01-2006 03:04:05 PM",
	"2-1-2006 15:04:05",
	"02-01-2006 15:04:05",
	"2/1/2006 3:04:05 PM",
	"02/01/2006 3:04:05 PM",
	"2/1/2006 3:04 PM",
	"02/01/2006 3:04 PM",
	"2/1/2006 15:04:05",
	"02/01/2006 15:04:05",
	"2/1/2006",
	"02/01/2006",
	"2-1-2006",
	"02-01-2006",
}

// dateKey normalizes a raw date string to YYYY-MM-DD for matching.
// If it can't be parsed, the trimmed raw string is returned so that
// identical raw values still match each other.
func dateKey(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return s
}
