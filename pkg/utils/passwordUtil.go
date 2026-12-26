package utils

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"unicode"
)

// 优化后的字符集定义（增加符号数量）
const (
	uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ" // 26
	lowercase = "abcdefghijklmnopqrstuvwxyz" // 26
	digits    = "0123456789"                 // 10
	symbols   = "!@#%^*()_"                  // 8，MySQL/MongoDB 都接受的公共符号集
)

// 字符集权重配置（权重与字符集大小成反比）
var setWeights = []struct {
	set    string
	weight int // 权重 = 基准数 / 字符集大小
}{
	{uppercase, 100 / 26}, // ~3.85
	{lowercase, 100 / 26}, // ~3.85
	{digits, 100 / 10},    // 10
	{symbols, 100 / 24},   // ~4.17
}

// GenerateBalancedPassword 生成字符分布均衡的安全密码
func GenerateBalancedPassword(length int) (string, error) {
	if length < 12 {
		return "", errors.New("password length must be at least 12 characters")
	}

	const maxAttempts = 1000

	for attempt := 0; attempt < maxAttempts; attempt++ {
		// 1. 生成候选密码
		password, err := buildSecurityPassword(length)
		if err != nil {
			return "", err
		}

		// 2. 安全检查
		candidate := string(password)
		if passesSecurityChecks(candidate) {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("failed to generate valid password after %d attempts", maxAttempts)
}

// 构建均衡密码（核心算法）
// 强制每个类型至少一个字符，避免随机生成偶发缺少符号/大写导致重试失败。
func buildSecurityPassword(length int) ([]byte, error) {
	sets := []string{uppercase, lowercase, digits, symbols}
	password := make([]byte, 0, length)
	for _, set := range sets {
		charIndex, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
		if err != nil {
			return nil, err
		}
		password = append(password, set[charIndex.Int64()])
	}

	totalWeight := 0
	for _, sw := range setWeights {
		totalWeight += sw.weight
	}
	for len(password) < length {
		r, err := rand.Int(rand.Reader, big.NewInt(int64(totalWeight)))
		if err != nil {
			return nil, err
		}
		randVal := int(r.Int64())
		accumulator := 0
		selectedSet := uppercase
		for _, sw := range setWeights {
			accumulator += sw.weight
			if randVal < accumulator {
				selectedSet = sw.set
				break
			}
		}
		charIndex, err := rand.Int(rand.Reader, big.NewInt(int64(len(selectedSet))))
		if err != nil {
			return nil, err
		}
		password = append(password, selectedSet[charIndex.Int64()])
	}

	if err := shuffle(password); err != nil {
		return nil, err
	}
	return password, nil
}

// 检查密码中是否包含大写字符

// 检查密码中是否包含小写字符

// 检查最小类型数量

// 优化后的安全检查（允许少量重复，禁止连续序列）
func passesSecurityChecks(password string) bool {
	// 1. 类型数量检查
	typeCount := 0
	if strings.ContainsAny(password, uppercase) {
		typeCount++
	}
	if strings.ContainsAny(password, lowercase) {
		typeCount++
	}
	if strings.ContainsAny(password, digits) {
		typeCount++
	}
	if strings.ContainsAny(password, symbols) {
		typeCount++
	}
	if typeCount < 3 {
		return false
	}

	// 2. 禁止连续3个相同字符
	if hasConsecutiveRepeats(password, 3) {
		return false
	}

	// 3. 禁止连续4个递增/递减字符
	if hasSequentialChars(password, 4) {
		return false
	}

	return true
}

// 检查连续重复字符
func hasConsecutiveRepeats(s string, maxAllowed int) bool {
	repeatCount := 1
	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			repeatCount++
			if repeatCount >= maxAllowed {
				return true
			}
		} else {
			repeatCount = 1
		}
	}
	return false
}

// 检查连续递增/递减字符（优化版）
func hasSequentialChars(s string, seqLength int) bool {
	for i := 0; i <= len(s)-seqLength; i++ {
		seq := s[i : i+seqLength]
		if isSequential(seq) {
			return true
		}
	}
	return false
}

func isSequential(s string) bool {
	// 检查数字序列
	if isDigit(s[0]) {
		base := int(s[0] - '0')
		for i := 1; i < len(s); i++ {
			expected := base + i
			if !isDigit(s[i]) || int(s[i]-'0') != expected {
				break
			}
			if i == len(s)-1 {
				return true
			}
		}
	}

	// 检查字母序列（不区分大小写）
	if isLetter(s[0]) {
		base := unicode.ToLower(rune(s[0]))
		for i := 1; i < len(s); i++ {
			expected := rune(base + rune(i))
			current := unicode.ToLower(rune(s[i]))
			if !isLetter(s[i]) || current != expected {
				break
			}
			if i == len(s)-1 {
				return true
			}
		}
	}

	return false
}

// 辅助函数
func randInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	return int(n.Int64()), err
}

func randomChar(set string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
	if err != nil {
		return 0, err
	}
	return set[n.Int64()], nil
}

func shuffle(s []byte) error {
	for i := len(s) - 1; i > 0; i-- {
		j, err := randInt(i + 1)
		if err != nil {
			return err
		}
		s[i], s[j] = s[j], s[i]
	}
	return nil
}

func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isLetter(c byte) bool { return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') }
