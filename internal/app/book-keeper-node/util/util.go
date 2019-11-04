package util

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha512"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"io"
)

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
