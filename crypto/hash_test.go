package crypto

import (
	"fmt"
	"slices"
	"testing"

	"github.com/go-playground/assert/v2"
)

func TestGenerateHash(t *testing.T) {
	sizes := []int{3, 5, 10}

	for _, length := range sizes {
		hash, err := GenerateHash(length)
		assert.Equal(t, nil, err)
		assert.Equal(t, length, len(hash))

		// Making sure random hash has been generated
		secondHash, err := GenerateHash(length)
		assert.Equal(t, nil, err)
		assert.NotEqual(t, hash, secondHash)
	}
}

func TestGenerateHashZeroLength(t *testing.T) {
	hash, err := GenerateHash(0)
	assert.Equal(t, nil, err)
	assert.Equal(t, "", hash)
}

func TestGenerateHash36(t *testing.T) {
	sizes := []int{3, 5, 10}

	for _, length := range sizes {
		hash, err := GenerateHash36(length)
		assert.Equal(t, nil, err)
		assert.Equal(t, length, len(hash))

		// Making sure random hash has been generated
		secondHash, err := GenerateHash36(length)
		assert.Equal(t, nil, err)
		assert.NotEqual(t, hash, secondHash)
	}
}

func TestGenerateHash64(t *testing.T) {
	sizes := []int{3, 5, 10}

	for _, length := range sizes {
		hash, err := GenerateHash64(length)
		assert.Equal(t, nil, err)
		assert.Equal(t, length, len(hash))

		// Making sure random hash has been generated
		secondHash, err := GenerateHash64(length)
		assert.Equal(t, nil, err)
		assert.NotEqual(t, hash, secondHash)
	}
}

func TestGenerateHashSpecial(t *testing.T) {
	sizes := []int{3, 5, 10}

	for _, length := range sizes {
		hash, err := GenerateHashSpecial(length)
		assert.Equal(t, nil, err)
		assert.Equal(t, length, len(hash))

		// Making sure random hash has been generated
		secondHash, err := GenerateHashSpecial(length)
		assert.Equal(t, nil, err)
		assert.NotEqual(t, hash, secondHash)
	}
}

func TestHash16(t *testing.T) {
	hash, err := Hash16()
	assert.Equal(t, nil, err)
	assert.Equal(t, 16, len(hash))
}

func TestHash32(t *testing.T) {
	hash, err := Hash32()
	assert.Equal(t, nil, err)
	assert.Equal(t, 32, len(hash))
}

func TestMustGenerateHash(t *testing.T) {
	hash := MustGenerateHash(10)
	assert.Equal(t, 10, len(hash))
}

func TestMustHash16(t *testing.T) {
	assert.Equal(t, 16, len(MustHash16()))
}

func TestMustHash32(t *testing.T) {
	assert.Equal(t, 32, len(MustHash32()))
}

func TestGenerateHashBase62Charset(t *testing.T) {
	// Let's check the scenario number of times to assure better randomness
	for i := 0; i < 100; i++ {
		hash, err := GenerateHash(1)
		assert.Equal(t, nil, err)

		if !slices.Contains([]byte(base62), hash[0]) {
			t.Errorf("Character %q is not in base62 charset", hash[0])
		}
	}
}

func TestGenerateHash64Charset(t *testing.T) {
	// Let's check the scenario number of times to assure better randomness
	for i := 0; i < 100; i++ {
		hash, err := GenerateHash64(1)
		assert.Equal(t, nil, err)

		if !slices.Contains([]byte(base62+base64Extra), hash[0]) {
			t.Errorf("Character %q is not in base64 charset", hash[0])
		}
	}
}

func TestGenerateHashSpecialCharset(t *testing.T) {
	// Let's check the scenario number of times to assure better randomness
	for i := 0; i < 100; i++ {
		hash, err := GenerateHashSpecial(1)
		assert.Equal(t, nil, err)

		if !slices.Contains([]byte(base62+base64Extra+baseSpecialChars), hash[0]) {
			t.Errorf("Character %q is not in baseSpecial charset", hash[0])
		}
	}
}

func TestGenerateHashSpecialContainsSpecialChars(t *testing.T) {
	// Making sure the attempt number is rather large
	attempts := 10000

	for i := 1; i <= attempts; i++ {
		hash, err := GenerateHashSpecial(1)
		assert.Equal(t, nil, err)

		// If random character is a special one break out and finish test
		if slices.Contains([]byte(baseSpecialChars), hash[0]) {
			return
		}

		// We have tried many times and failed to generate special character
		if i == attempts {
			t.Errorf("Failed to generate a special character after %d attempts", i)
		}
	}
}

func BenchmarkGenerateHash(b *testing.B) {
	lengths := []int{3, 5, 10, 15, 20}

	for _, length := range lengths {
		b.Run(fmt.Sprintf("benchmark-length-%d", length), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				GenerateHash(length)
			}
		})
	}
}
