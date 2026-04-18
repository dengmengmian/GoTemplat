// Package password provides password strength validation, hashing, and verification.
package password

// 本文件封装密码强度校验、哈希和校验逻辑。

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	minLength = 8
	maxLength = 72
)

// Hash 对原始密码进行安全哈希。
func Hash(raw string) (string, error) {
	if err := ValidateNew(raw); err != nil {
		return "", err
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// Verify 校验密码与哈希结果是否匹配。
func Verify(hashed, raw string) bool {
	if !isBCryptHash(hashed) {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(raw)) == nil
}

// ValidateNew 校验新密码是否满足复杂度要求。
func ValidateNew(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("password cannot be empty")
	}
	if raw != strings.TrimSpace(raw) {
		return fmt.Errorf("password cannot start or end with whitespace")
	}
	if utf8.RuneCountInString(raw) < minLength {
		return fmt.Errorf("password must be at least %d characters", minLength)
	}
	if len(raw) > maxLength {
		return fmt.Errorf("password must be at most %d bytes", maxLength)
	}

	var hasLetter, hasDigit bool
	for _, r := range raw {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return fmt.Errorf("password must include both letters and digits")
	}
	return nil
}

// isBCryptHash 判断给定字符串是否为受支持的 bcrypt 哈希。
func isBCryptHash(hashed string) bool {
	return strings.HasPrefix(hashed, "$2a$") || strings.HasPrefix(hashed, "$2b$") || strings.HasPrefix(hashed, "$2y$")
}
