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
	log.Println("=== Seeding open_items ===")

	path := filepath.Join("data", "openitem.csv")
	f, err := os.Open(path)
	if err != nil {
		log.Fatal("open file:", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.LazyQuotes = true
	if _, err := r.Read(); err != nil {
		log.Fatal("skip header:", err)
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

		item, err := parseRow(rec)
		if err != nil {
			skipped++
			continue
		}
		batch = append(batch, item)

		if len(batch) >= batchSize {
			if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&batch).Error; err != nil {
				log.Fatal("insert batch:", err)
			}
			total += len(batch)
			log.Printf("open_items: %d inserted...", total)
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

func parseRow(r []string) (models.OpenItem, error) {
	if len(r) < 23 {
		return models.OpenItem{}, fmt.Errorf("short row: %d cols", len(r))
	}

	openItemID, err := strconv.ParseInt(trim(r[0]), 10, 64)
	if err != nil {
		return models.OpenItem{}, fmt.Errorf("bad openitemid: %v", err)
	}

	docDate, _ := parseTime(r[7])
	docTime, _ := strconv.Atoi(trim(r[8]))
	creDate, _ := parseTime(r[10])
	lastUpd, _ := strconv.ParseInt(trim(r[11]), 10, 64)
	docAmt, _ := strconv.ParseFloat(trim(r[13]), 64)
	postDate, _ := parseTime(r[14])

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
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		*ptr = &f
	}
}

var myt = time.FixedZone("WIB", 7*60*60)

func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.ParseInLocation(layout, s, myt); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse time %q", s)
}
