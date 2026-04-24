package crypto

import (
	"crypto/rand"
	"math/big"
)

const base36 = "abcdefghijklmnopqrstuvwxyz0123456789"
const base62 = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const base64Extra = "-_"
const baseSpecialChars = "!?@$#%^&*()+="

// GenerateHash generates a cryptographically secure random hash from base62
// (lowercase letters, uppercase letters and digits) with a given length.
func GenerateHash(length int) (string, error) {
	return generate(base62, length)
}

// MustGenerateHash generates a cryptographically secure random hash from base62.
// It panics if the underlying random source fails - use when failure is unrecoverable.
func MustGenerateHash(length int) string {
	hash, err := GenerateHash(length)
	if err != nil {
		panic(err)
	}
	return hash
}

// GenerateHash36 generates a cryptographically secure random hash from base36
// (lowercase letters and digits) with a given length.
func GenerateHash36(length int) (string, error) {
	return generate(base36, length)
}

// MustGenerateHash36 generates a cryptographically secure random hash from base36.
// It panics if the underlying random source fails.
func MustGenerateHash36(length int) string {
	hash, err := GenerateHash36(length)
	if err != nil {
		panic(err)
	}
	return hash
}

// GenerateHash64 generates a cryptographically secure random hash from a base64-like
// character set (base62 plus "-" and "_") with a given length.
func GenerateHash64(length int) (string, error) {
	return generate(base62+base64Extra, length)
}

// MustGenerateHash64 generates a cryptographically secure random hash from a base64-like
// character set. It panics if the underlying random source fails.
func MustGenerateHash64(length int) string {
	hash, err := GenerateHash64(length)
	if err != nil {
		panic(err)
	}
	return hash
}

// GenerateHashSpecial generates a cryptographically secure random hash from an extended
// character set (base62, "-_" and special characters "!?@$#%^&*()+=" ) with a given length.
func GenerateHashSpecial(length int) (string, error) {
	return generate(base62+base64Extra+baseSpecialChars, length)
}

// MustGenerateHashSpecial generates a cryptographically secure random hash from an extended
// character set. It panics if the underlying random source fails.
func MustGenerateHashSpecial(length int) string {
	hash, err := GenerateHashSpecial(length)
	if err != nil {
		panic(err)
	}
	return hash
}

// generate produces a random string of the given length using characters from charset.
// It uses crypto/rand for cryptographically secure randomness.
func generate(charset string, length int) (string, error) {
	if length <= 0 {
		return "", nil
	}

	hash := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))

	for i := range hash {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		hash[i] = charset[num.Int64()]
	}

	return string(hash), nil
}

// Hash16 generates a 16-character cryptographically secure hash from base62.
func Hash16() (string, error) {
	return GenerateHash(16)
}

// MustHash16 generates a 16-character hash or panics on error.
func MustHash16() string {
	return MustGenerateHash(16)
}

// Hash32 generates a 32-character cryptographically secure hash from base62.
func Hash32() (string, error) {
	return GenerateHash(32)
}

// MustHash32 generates a 32-character hash or panics on error.
func MustHash32() string {
	return MustGenerateHash(32)
}
