package provision

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

const (
	generatedPasswordLength = 20
	generatedPasswordPrefix = "Dba1!"
)

// GenerateDefaultPassword 生成满足当前默认数据库规则的创建密码。
func GenerateDefaultPassword() (string, error) {
	return generatePassword(generatedPasswordLength)
}

func generatePassword(length int) (string, error) {
	const alphabet = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789_+-&=!@#$%^*()"
	if length < 8 {
		length = 8
	}
	var b strings.Builder
	b.WriteString(generatedPasswordPrefix)
	for i := len(generatedPasswordPrefix); i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", fmt.Errorf("generate password: %w", err)
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return b.String(), nil
}
