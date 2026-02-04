package shortener

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"math/big"
)

const (
	// Base62 character set for URL-safe encoding
	base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// DefaultCodeLength is the default length for generated short codes
	DefaultCodeLength = 7
)

// GenerateShortCode generates a cryptographically random short code
func GenerateShortCode(length int) (string, error) {
	if length <= 0 {
		length = DefaultCodeLength
	}

	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(base62Chars)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = base62Chars[num.Int64()]
	}

	return string(result), nil
}

// HashAndEncode creates a short code from input using SHA-256 and base62 encoding
func HashAndEncode(input string, length int) string {
	if length <= 0 {
		length = DefaultCodeLength
	}

	hash := sha256.Sum256([]byte(input))
	num := binary.BigEndian.Uint64(hash[:8])

	return encodeBase62(num, length)
}

// encodeBase62 encodes a number to base62 with specified length
func encodeBase62(num uint64, length int) string {
	if num == 0 {
		return string(base62Chars[0])
	}

	result := make([]byte, length)
	base := uint64(len(base62Chars))

	for i := length - 1; i >= 0; i-- {
		result[i] = base62Chars[num%base]
		num /= base
	}

	return string(result)
}

// GenerateID generates a unique ID using crypto/rand
func GenerateID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return encodeBase62(binary.BigEndian.Uint64(b[:8]), 12), nil
}
