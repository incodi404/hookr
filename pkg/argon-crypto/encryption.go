package argoncrypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory      = 64 * 1024
	iterations  = 3
	parallelism = 2
	saltLength  = 16
	keyLength   = 32
)

func HashString(str string) (string, error) {
	salt := make([]byte, saltLength)

	// generate random salt
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// generating the hash
	hash := argon2.IDKey(
		[]byte(str),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	finalStr := encodedSalt + "$" + encodedHash

	return finalStr, nil
}

func VerifyEncodedString(str, encoded_str string) bool {
	splittedStr := strings.Split(encoded_str, "$")
	if len(splittedStr) != 2 {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(splittedStr[0])
	if err != nil {
		return false
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(splittedStr[1])
	if err != nil {
		return false
	}

	actualHash := argon2.IDKey(
		[]byte(str),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	return subtle.ConstantTimeCompare(expectedHash, actualHash) == 1
}
