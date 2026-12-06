package pkg

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func GenerateOTP() (string, error) {
	maxNum := big.NewInt(1000000)

	n, err := rand.Int(rand.Reader, maxNum)
	if err != nil {
		return "", err
	}

	// Forcing 6 characters and padding with zeroes if needed
	return fmt.Sprintf("%06d", n.Int64()), nil
}
