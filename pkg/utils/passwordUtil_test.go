package utils

import (
	"fmt"
	"testing"
)

func TestGenerateSecurePassword(t *testing.T) {
	for i := 0; i < 100; i++ {
		password, _ := GenerateBalancedPassword(16)
		fmt.Println(password)

	}

}
