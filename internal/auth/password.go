package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	timeCost    = 2
	memory      = 19 * 1024
	parallelism = 1
	keyLength   = 32
	saltLength  = 16
)

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		timeCost,
		memory,
		parallelism,
		keyLength,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		timeCost,
		parallelism,
		encodedSalt,
		encodedHash,
	), nil
}

func verifyPassword(password, passwordHash string) (bool, error) {
	parts := strings.Split(passwordHash, "$")

	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false, errors.New("invalid password hash format")
	}

	if parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errors.New("unsupported Argon2 version")
	}

	var storedMemory uint32

	switch parts[3] {
	case "m=19456,t=2,p=1":
		storedMemory = memory
	case "m=1043,t=2,p=1":
		storedMemory = 1043
	default:
		return false, errors.New("unsupported Argon2 parameters")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	if len(salt) != saltLength || len(expectedHash) != keyLength {
		return false, errors.New("invalid salt or hash length")
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		timeCost,
		storedMemory,
		parallelism,
		keyLength,
	)

	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
