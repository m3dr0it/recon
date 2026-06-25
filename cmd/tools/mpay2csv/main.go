package main

import (
	"encoding/csv"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/extrame/xls"
)

// canonical output column order, must match the XLS header names (case-insensitive)
var canonicalHeaders = []string{
	"Transaction Type",
	"Payment Type",
	"Billing Name",
	"Invoice No",
	"Approval Code",
	"Payment Status",
	"Payment Date",
	"Currency",
	"Amount",
	"MPay Reference No",
}

func main() {
	pattern := filepath.Join("data", "MPAY APRIL 2026", "*.xls")
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		log.Fatalf("no xls files found at %s", pattern)
	}

	out, err := os.Create(filepath.Join("data", "MPAY APRIL 2026", "merged.csv"))
	if err != nil {
		log.Fatal("create merged.csv:", err)
	}
	defer out.Close()

	w := csv.NewWriter(out)
	defer w.Flush()

	if err := w.Write(canonicalHeaders); err != nil {
		log.Fatal("write header:", err)
	}

	total := 0

	for _, path := range files {
		wb, err := xls.Open(path, "utf-8")
		if err != nil {
			log.Printf("open %s: %v", path, err)
			continue
		}

		sheet := wb.GetSheet(0)
		if sheet == nil {
			log.Printf("no sheet in %s", path)
			continue
		}

		// build column name → index mapping from this file's header row
		colIdx := buildColIndex(sheet)
		if len(colIdx) == 0 {
			log.Printf("WARN no recognizable header in %s, skipping", path)
			continue
		}

		for i := 1; i <= int(sheet.MaxRow); i++ {
			row := sheet.Row(i)
			if row == nil {
				continue
			}

			raw := readRow(row)
			if isAllEmpty(raw) {
				continue
			}

			out := make([]string, len(canonicalHeaders))
			for j, name := range canonicalHeaders {
				if idx, ok := colIdx[normalize(name)]; ok && idx < len(raw) {
					out[j] = raw[idx]
				}
			}

			// skip rows with no identifying fields (Invoice No + Payment Date both empty)
			// these are ghost/summary rows present in the XLS with no usable transaction data
			if out[3] == "" && out[6] == "" {
				continue
			}

			if err := w.Write(out); err != nil {
				log.Fatal("write row:", err)
			}
			total++
		}
	}

	log.Printf("=== Done: %d rows written to merged.csv ===", total)
}

func buildColIndex(sheet *xls.WorkSheet) map[string]int {
	row := sheet.Row(0)
	if row == nil {
		return nil
	}
	raw := readRow(row)
	idx := make(map[string]int, len(raw))
	for i, v := range raw {
		key := normalize(v)
		if key != "" {
			idx[key] = i
		}
	}
	return idx
}

func readRow(row *xls.Row) []string {
	cols := make([]string, row.LastCol()+1)
	for c := 0; c <= row.LastCol(); c++ {
		v := row.Col(c)
		v = strings.ReplaceAll(v, "\x00", "")
		cols[c] = strings.TrimSpace(v)
	}
	return cols
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func isAllEmpty(cols []string) bool {
	for _, v := range cols {
		if v != "" {
			return false
		}
	}
	return true
}
