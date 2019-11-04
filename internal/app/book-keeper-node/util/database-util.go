package util

import (
	"bitbucket.org/project-alkemi/book-keeper-node/internal/app/book-keeper-node/models"
	"errors"
	"github.com/jinzhu/gorm"
)


func GetEthereumDataModel(db *gorm.DB) (*models.EthereumDataModel, error) {

	ethereumDataModel := new(models.EthereumDataModel)

	if db == nil {
		return nil, errors.New("database connection is nil")
	}

	findError := db.First(&ethereumDataModel, 1).Error

	if findError != nil {
		return nil, errors.New("error finding the ethereum data model")
	}

	return ethereumDataModel, nil

}
