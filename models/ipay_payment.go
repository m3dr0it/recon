package models

import (
	"time"

	"gorm.io/gorm"
)

type IpayPayment struct {
	gorm.Model
	PaymentDate      time.Time `json:"payment_date"`
	TransID          string    `json:"trans_id" gorm:"type:varchar(50);uniqueIndex"`
	MerchantRefNo    string    `json:"merchant_ref_no" gorm:"type:varchar(50)"`
	MerchantCode     string    `json:"merchant_code" gorm:"type:varchar(20)"`
	MerchantName     string    `json:"merchant_name" gorm:"type:varchar(100)"`
	PaymentMethod    string    `json:"payment_method" gorm:"type:varchar(50)"`
	PaymentCategory  string    `json:"payment_category" gorm:"type:varchar(50)"`
	CardType         string    `json:"card_type" gorm:"type:varchar(50)"`
	UserName         string    `json:"user_name" gorm:"type:varchar(100)"`
	ProdDesc         string    `json:"prod_desc" gorm:"type:varchar(255)"`
	Remark           string    `json:"remark" gorm:"type:text"`
	TerminalID       string    `json:"terminal_id" gorm:"type:varchar(50)"`
	OriginalCurrency string    `json:"original_currency" gorm:"type:varchar(10)"`
	ForexRate        *float64  `json:"forex_rate" gorm:"type:numeric(15,6)"`
	OriginalAmount   float64   `json:"original_amount" gorm:"type:numeric(15,2)"`
	Amount           float64   `json:"amount" gorm:"type:numeric(15,2)"`
	Discount         float64   `json:"discount" gorm:"type:numeric(15,2)"`
	Finance          float64   `json:"finance" gorm:"type:numeric(15,2)"`
	GST              float64   `json:"gst" gorm:"type:numeric(15,2)"`
	Commission       float64   `json:"commission" gorm:"type:numeric(15,2)"`
	Total            float64   `json:"total" gorm:"type:numeric(15,2)"`
	Status           string    `json:"status" gorm:"type:varchar(20)"`
	PaymentNotice    string    `json:"payment_notice" gorm:"type:varchar(255)"`
}

func (IpayPayment) TableName() string {
	return "ipay_payments"
}
