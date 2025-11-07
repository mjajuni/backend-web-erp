package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword mengubah plaintext password jadi hash bcrypt
// default cost = 12 (bisa diturunkan ke 10 di dev)
func HashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword membandingkan plaintext dengan hash tersimpan
func CheckPassword(plain, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	return err == nil
}
