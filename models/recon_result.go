package models

import "time"

type ReconResult struct {
	ID                int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	CreatedAt         time.Time  `json:"created_at"`
	TransID           string     `json:"transid" gorm:"type:varchar(100);column:transid"`
	OpenItemID        *int64     `json:"open_item_id" gorm:"column:open_item_id"`
	MpayTransactionID *int64     `json:"mpay_transaction_id" gorm:"column:mpay_transaction_id"`
	OpenItemAmount    *float64   `json:"open_item_amount" gorm:"type:numeric(15,2);column:open_item_amount"`
	MpayAmount        *float64   `json:"mpay_amount" gorm:"type:numeric(15,2);column:mpay_amount"`
	AmountDiff        *float64   `json:"amount_diff" gorm:"type:numeric(15,2);column:amount_diff"`
	Status            string     `json:"status" gorm:"type:varchar(30);column:status"`
	DocDate           *time.Time `json:"doc_date" gorm:"column:doc_date"`
	PaymentDate       *time.Time `json:"payment_date" gorm:"column:payment_date"`
	IsFixed           bool       `json:"is_fixed" gorm:"column:is_fixed;default:false"`
	Notes             *string    `json:"notes" gorm:"type:text;column:notes"`
}

func (ReconResult) TableName() string {
	return "recon_results"
}
