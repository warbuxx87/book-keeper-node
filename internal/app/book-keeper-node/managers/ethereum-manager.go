package managers

import (
	"context"
	"crypto/ecdsa"
	"github.com/awnumar/memguard"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/sirupsen/logrus"
)

type EthereumManager struct {
	EthereumUrl        string
	EthereumAddress    string
	EthereumPrivateKey *memguard.Enclave
}

func (ethereumManager *EthereumManager) CreateNewEthWallet() (string, string) {

	privateKey, err := crypto.GenerateKey()
	if err != nil {
		logrus.Fatal(err)
	}

	privateKeyBytes := crypto.FromECDSA(privateKey)

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)

	if !ok {
		logrus.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()

	return address, hexutil.Encode(privateKeyBytes)[2:]

}

func (ethereumManager *EthereumManager) GetEthWalletBalance() int64 {

	client, err := ethclient.Dial(ethereumManager.EthereumUrl)
	if err != nil {
		logrus.Fatal(err)
	}

	account := common.HexToAddress(ethereumManager.EthereumAddress)

	balance, err := client.BalanceAt(context.Background(), account, nil)

	if err != nil {
		logrus.Fatal(err)
	}

	return balance.Int64()
}
