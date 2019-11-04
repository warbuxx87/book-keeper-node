package managers

import (
	"context"
	"crypto/ecdsa"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/sirupsen/logrus"
)

type EthereumManager struct {

}

func (ethereumManager *EthereumManager) CreateNewEthWallet() (string, string) {

	privateKey, err := crypto.GenerateKey()
	if err != nil {
		logrus.Fatal(err)
	}

	privateKeyBytes := crypto.FromECDSA(privateKey)
	logrus.Println(hexutil.Encode(privateKeyBytes)[2:])

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		logrus.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	logrus.Println(hexutil.Encode(publicKeyBytes)[4:])

	address := crypto.PubkeyToAddress(*publicKeyECDSA).Hex()
	logrus.Println(address) // 0x96216849c49358B10257cb55b28eA603c874b05E

	return address, hexutil.Encode(privateKeyBytes)[2:]

}

func (ethereumManager *EthereumManager) GetEthWalletBalance(address string) int64 {

	client, err := ethclient.Dial("https://rinkeby.infura.io/")
	if err != nil {
		logrus.Fatal(err)
	}

	account := common.HexToAddress(address)

	balance, err := client.BalanceAt(context.Background(), account, nil)

	if err != nil {
		logrus.Fatal(err)
	}

	return balance.Int64()
}
