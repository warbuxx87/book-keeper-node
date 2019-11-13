package util

import (
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/managers"
	"github.com/jinzhu/gorm"
)

type DataContext struct {
	Database        *gorm.DB
	EthManager      *managers.EthereumManager
	DataRelayClient *managers.DataRelayClient
}
