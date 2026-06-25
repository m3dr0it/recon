package models

import (
	"time"

	"gorm.io/gorm"
)

type MpayTransaction struct {
	gorm.Model
	TransactionType string    `json:"transaction_type" gorm:"type:varchar(50)"`
	PaymentType     string    `json:"payment_type" gorm:"type:varchar(100)"`
	BillingName     string    `json:"billing_name" gorm:"type:varchar(255)"`
	InvoiceNo       string    `json:"invoice_no" gorm:"type:varchar(100);uniqueIndex"`
	ApprovalCode    string    `json:"approval_code" gorm:"type:varchar(255)"`
	PaymentStatus   string    `json:"payment_status" gorm:"type:varchar(50)"`
	PaymentDate     time.Time `json:"payment_date"`
	Currency        string    `json:"currency" gorm:"type:varchar(10)"`
	Amount          float64   `json:"amount" gorm:"type:numeric(15,2)"`
	MPayReferenceNo string    `json:"mpay_reference_no" gorm:"type:varchar(100)"`
}

func (MpayTransaction) TableName() string {
	return "mpay_transactions"
}
