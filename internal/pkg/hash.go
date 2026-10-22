package pkg

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Current OWASP recommendations.
const (
	argon2Time        = 1         // Number of iterations over memory
	argon2Memory      = 64 * 1024 // 64 MB of memory
	argon2Threads     = 4         // Match against your CPU cores
	saltLength        = 16        // 128-bit salt
	keyLength         = 32        // 256-bit derived key
	opaqueTokenLength = 32
)

var (
	ErrInvalidHash         = errors.New("the encoded hash is not in the correct format")
	ErrIncompatibleVersion = errors.New("incompatible version of argon2")
)

// PHC Is the Password Hashing Competition string format. It is a standardized
// way to represent a hashed password as a single readable ASCII string
// The format is as follows:
// $ [ALGORITHM] $ [VERSION] $ [PARAMS] $ [SALT] $ [HASH]
//
// Params includes : Memory(m), Time(t), Parallelism(p)
//
// Salt and hash is base64 encoded. This is done because, we get back raw
// binary data from the function with control characters. Storing raw binary
// directly in a TEXT column inside database and transmit it over the network
// can lead the system to misinterpret things. Control characters like "0x00"
// and "0x0A" can cause misbehaviors.
//
// That is why, base64 encoding over binary data is "safe text" without any
// corruption risks.
//
// Finally, the benefits of using the PHC format is:
// 1. There is no need to maintain password_hash, password_salt columns
// 2. If there is a need to tweak the parameters, it can be done seamlessly
//    without breaking logins for existing users. If an old user has parameter
//    p1 and now our server is using p2, the we can silently re-hash their
//    data using the new settings thus allowing simple migration

func Hash(s string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(s), salt, argon2Time, argon2Memory, argon2Threads, keyLength)

	// -- Standard PHC format
	// Here, we are using RawStdEncoding and not StdEncoding. This is because the
	// latter tends to introduce "=" as padding to the string to keep the string
	// lenght as a mulitple of 4. Eg: c2FsdA==
	// However, the PHC format alraeady has "$" as separator and there is no need
	// for the equal sign / padding. The hashes a slightly shorter, cleaner and
	// better compliant with cryptography standards of 2026.
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b4Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argon2Memory,
		argon2Time,
		argon2Threads,
		b64Salt,
		b4Hash,
	)

	return encodedHash, nil
}

func VerifyHash(unhashedString, hashedString string) (bool, error) {
	var version int
	var memory, time uint32
	var threads uint8

	parts := strings.Split(hashedString, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}

	// Verifying version, time, memory and threads
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, err
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return false, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	// Derieving the key from the incoming parameters
	actualHash := argon2.IDKey([]byte(unhashedString), salt, time, memory, threads, uint32(len(expectedHash)))

	if subtle.ConstantTimeCompare(expectedHash, actualHash) == 1 {
		return true, nil
	}

	return false, nil

}

func GenerateOpaqueToken() (string, error) {
	rawToken := make([]byte, opaqueTokenLength)
	if _, err := rand.Read(rawToken); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(rawToken), nil
}

// GenerateDigits returns a zero-padded numeric code of length n.
func GenerateDigits(n int) (string, error) {
	if n < 1 || n > 12 {
		return "", errors.New("digit length out of range")
	}
	limit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	value, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*s", n, value.String()), nil
}

func HashOpaqueToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
