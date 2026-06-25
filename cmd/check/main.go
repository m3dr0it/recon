package main

import (
	"fmt"
	"log"
	"recon/config"
)

func main() {
	config.ConnectDB()
	db := config.DB

	var openCount, mpayCount int64
	if err := db.Raw("SELECT COUNT(*) FROM open_items").Scan(&openCount).Error; err != nil {
		log.Fatal(err)
	}
	if err := db.Raw("SELECT COUNT(*) FROM mpay_transactions").Scan(&mpayCount).Error; err != nil {
		log.Fatal(err)
	}

	fmt.Printf("open_items:        %d rows\n", openCount)
	fmt.Printf("mpay_transactions: %d rows\n", mpayCount)
}
