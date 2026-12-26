// Package security băm mật khẩu và sinh token.
package security

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"github.com/KemService/account_service/internal/platform/fault"
)

const (
	argonMemory      = 64 * 1024
	argonIterations  = 3
	argonParallelism = 2
	argonSaltLength  = 16
	argonKeyLength   = 32

	minPasswordLen = 8
	maxPasswordLen = 128
)

// slots giới hạn số lần băm đồng thời vì mỗi lần dùng 64 MiB.
var slots = make(chan struct{}, max(2, runtime.GOMAXPROCS(0)/argonParallelism))

func derive(password string, salt []byte, iterations, memory uint32, parallelism uint8, length uint32) []byte {
	slots <- struct{}{}
	defer func() { <-slots }()
	return argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, length)
}

// CheckNewPassword kiểm tra độ dài mật khẩu mới.
func CheckNewPassword(field, password string) error {
	if n := utf8.RuneCountInString(password); n < minPasswordLen || n > maxPasswordLen {
		return fault.Validation(field, fmt.Sprintf("password must be %d-%d characters", minPasswordLen, maxPasswordLen))
	}
	return nil
}

// HashPassword băm mật khẩu bằng Argon2id, trả chuỗi PHC.
func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	key := derive(password, salt, argonIterations, argonMemory, argonParallelism, argonKeyLength)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonIterations, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// VerifyPassword so mật khẩu với chuỗi PHC do HashPassword tạo.
func VerifyPassword(password, encoded string) (bool, error) {
	invalid := errors.New("security: invalid argon2id hash")
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, invalid
	}
	var version int
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, invalid
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil || iterations == 0 || parallelism == 0 {
		return false, invalid
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, invalid
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, invalid
	}
	// Mật khẩu quá dài không thể đúng; bỏ qua để khỏi tốn CPU.
	if len(password) > maxPasswordLen*utf8.UTFMax {
		return false, nil
	}
	got := derive(password, salt, iterations, memory, parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// NewToken sinh token ngẫu nhiên 32 byte.
func NewToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// HashToken là giá trị lưu trong DB thay cho token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// EqualSecret so hai secret trong thời gian không đổi.
func EqualSecret(a, b string) bool {
	x, y := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(x[:], y[:]) == 1
}
