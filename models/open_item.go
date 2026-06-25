package models

import "time"

type OpenItem struct {
	OpenItemID   int64     `json:"openitemid" gorm:"primaryKey;column:openitemid;autoIncrement:false"`
	CustID       string    `json:"custid" gorm:"type:varchar(50);column:custid"`
	CouncilID    string    `json:"councilid" gorm:"type:varchar(100);column:councilid"`
	ParkingID    *string   `json:"parkingid" gorm:"type:varchar(100);column:parkingid"`
	TransID      *string   `json:"transid" gorm:"type:varchar(100);column:transid"`
	ReloadID     *string   `json:"reloadid" gorm:"type:varchar(100);column:reloadid"`
	DocType      string    `json:"doctype" gorm:"type:char(1);column:doctype"`
	DocDate      time.Time `json:"docdate" gorm:"column:docdate"`
	DocTime      int       `json:"doctime" gorm:"column:doctime"`
	DrCr         string    `json:"drcr" gorm:"type:char(1);column:drcr"`
	CreDate      time.Time `json:"credate" gorm:"column:credate"`
	LastUpd      int64     `json:"lastupd" gorm:"column:lastupd"`
	LastUsr      string    `json:"lastusr" gorm:"type:varchar(50);column:lastusr"`
	DocAmt       float64   `json:"docamt" gorm:"type:numeric(15,2);column:docamt"`
	PostDate     time.Time `json:"postdate" gorm:"column:postdate"`
	Channel      string    `json:"channel" gorm:"type:varchar(50);column:channel"`
	FromType     *string   `json:"fromtype" gorm:"type:varchar(50);column:fromtype"`
	GstAmt       *float64  `json:"gstamt" gorm:"type:numeric(15,2);column:gstamt"`
	GstRate      *float64  `json:"gstrate" gorm:"type:numeric(10,4);column:gstrate"`
	ConvFee      *float64  `json:"convfee" gorm:"type:numeric(15,2);column:convfee"`
	SubCouncilID *string   `json:"subcouncilid" gorm:"type:varchar(100);column:subcouncilid"`
	RefNum       *string   `json:"refnum" gorm:"type:varchar(100);column:refnum"`
	Flag         *string   `json:"flag" gorm:"type:char(1);column:flag"`
}

func (OpenItem) TableName() string {
	return "open_items"
}
