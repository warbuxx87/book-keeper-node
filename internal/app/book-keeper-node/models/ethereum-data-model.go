package models

import "github.com/jinzhu/gorm"

type EthereumDataModel struct {
	gorm.Model

	PublicKey             string
	SecretKey             string
	RecoveryKey           string
	SmartContractAddress  string
	AlkemiContractAddress string
	Initialized           bool
}
