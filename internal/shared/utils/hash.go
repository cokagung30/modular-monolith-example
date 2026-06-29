package utils

import "golang.org/x/crypto/bcrypt"

// HashPassword menghasilkan bcrypt hash dari plain-text password.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword memverifikasi apakah plain-text password cocok dengan hash yang tersimpan.
func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
