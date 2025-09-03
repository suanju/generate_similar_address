package model

import (
	"time"
)

type TailType string

const (
	TailTypeDigit  TailType = "digit"
	TailTypeLetter TailType = "letter"
	TailTypeMixed  TailType = "mixed"
)

type TronAddress struct {
	ID         uint64    `gorm:"column:id;type:bigint;primaryKey;autoIncrement;comment:主键ID"`
	Address    string    `gorm:"column:address;type:varchar(64);uniqueIndex;not null;comment:Tron 地址"`
	PrivateKey string    `gorm:"column:private_key;type:char(64);not null;comment:私钥(HEX)"`
	TailLength int       `gorm:"column:tail_length;type:int;not null;comment:尾号连续个数"`
	TailType   TailType  `gorm:"column:tail_type;type:enum('digit','letter','mixed');not null;comment:尾号类型"`
	CreatedAt  time.Time `gorm:"column:created_at;type:timestamp;default:CURRENT_TIMESTAMP;comment:创建时间"`
	Remark     *string   `gorm:"column:remark;type:varchar(255);comment:备注"`
}

func (TronAddress) TableName() string {
	return "tron_addresses"
}
