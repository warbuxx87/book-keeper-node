package util

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha512"
	"encoding/json"
	"fmt"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
)

type Configuration struct {
	ListenIp       string
	ListenPort     int
	SentryUrl      string
	RegisterKey    string
	CheckInTimeout int
	// 0 = Info, 1 = Debug
	LogLevel int
}

type ActionResult struct {
}

func BCryptHashPassword(password string) ([]byte, error) {
	generatedHash, generateHashError := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if generateHashError != nil {
		return []byte{}, generateHashError
	}

	return generatedHash, nil
}

// verifyPassword will return nil if inputPassword is same as hashedPassword
func BCryptVerifyPassword(inputPassword, hashedPassword string) error {
	compareHashError := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(inputPassword))
	if compareHashError != nil {
		return compareHashError
	}

	return nil
}

func GenerateSha512Hash(data []byte) []byte {
	shaData := sha512.Sum512(data)
	return shaData[:]
}

func EncryptData(data []byte, passphrase string) ([]byte, error) {

	generatedHash := GenerateSha512Hash([]byte(passphrase))

	block, blockCipherError := aes.NewCipher(generatedHash[:32])

	if blockCipherError != nil {
		return []byte{}, blockCipherError
	}

	gcm, gcmError := cipher.NewGCM(block)

	if gcmError != nil {
		return []byte{}, gcmError
	}

	nonce := make([]byte, gcm.NonceSize())

	_, readError := io.ReadFull(rand.Reader, nonce)

	if readError != nil {
		return []byte{}, readError
	}

	cipherText := gcm.Seal(nonce, nonce, data, generatedHash[32:])
	return cipherText, nil
}

func DecryptData(data []byte, passphrase string) ([]byte, error) {

	generatedHash := GenerateSha512Hash([]byte(passphrase))

	block, blockCipherError := aes.NewCipher(generatedHash[:32])

	if blockCipherError != nil {
		return []byte{}, blockCipherError
	}

	gcm, gcmError := cipher.NewGCM(block)
	if gcmError != nil {
		return []byte{}, gcmError
	}
	nonceSize := gcm.NonceSize()
	nonce, cipherText := data[:nonceSize], data[nonceSize:]
	plainText, plainTextError := gcm.Open(nil, nonce, cipherText, generatedHash[32:])
	if plainTextError != nil {
		return []byte{}, plainTextError
	}
	return plainText, nil

}

func LoadConfigurationFile(filename string) (*Configuration, error) {
	configPath, err := resolveConfigPath(filename)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(configPath); err != nil {
		if err := generateDefaultConfig(filename); err != nil {
			return nil, err
		}
	}
	log.Printf("Loading configuration from %s", configPath)
	configuration := Configuration{}
	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &configuration); err != nil {
		return nil, err
	}
	return &configuration, nil
}

func resolveConfigPath(filename string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, "configs", filename), nil
}

func generateDefaultConfig(filename string) error {
	configPath, err := resolveConfigPath(filename)
	if err != nil {
		return err
	}
	cfg := defaultConfig()
	data, err := json.MarshalIndent(cfg, "", "\t")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(configPath, data, 0664)
}

func defaultConfig() *Configuration {
	return &Configuration{
		ListenIp:       "127.0.0.1",
		ListenPort:     7070,
		SentryUrl:      "",
		RegisterKey:    "registerme",
		CheckInTimeout: 30,
		LogLevel:       1,
	}
}

func ShowBanner() {

	fmt.Printf(`
    ___    ____                  _             ____  __ __ _   __
   /   |  / / /_____  ____ ___  (_)           / __ )/ //_// | / /
  / /| | / / //_/ _ \/ __  __ \/ /  ______   / __  / ,<  /  |/ /
 / ___ |/ / ,< /  __/ / / / / / /  /_____/  / /_/ / /| |/ /|  /
/_/  |_/_/_/|_|\___/_/ /_/ /_/_/           /_____/_/ |_/_/ |_/

`)

	fmt.Printf("- Alkemi - Book Keeper Node - V 0.0.1")
	fmt.Printf("\n")
	fmt.Printf("\n")
}
