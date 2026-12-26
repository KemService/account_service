// Package validate kiểm tra các trường hồ sơ dùng chung.
package validate

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KemService/account_service/internal/platform/fault"
)

// DisplayName cắt khoảng trắng và kiểm tra tên; required=false cho phép rỗng.
func DisplayName(v string, required bool) (string, error) {
	v = strings.TrimSpace(v)
	n := utf8.RuneCountInString(v)
	if (required && n == 0) || n > 64 || !utf8.ValidString(v) || strings.ContainsFunc(v, unicode.IsControl) {
		return "", fault.Validation("display_name", "display name must be 1-64 characters without control characters")
	}
	return v, nil
}

// Email cắt khoảng trắng và kiểm tra địa chỉ; required=false cho phép rỗng.
func Email(v string, required bool) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" && !required {
		return "", nil
	}
	// ParseAddress cũng nhận "Tên <a@b>", nên địa chỉ phải trùng nguyên chuỗi.
	addr, err := mail.ParseAddress(v)
	if err != nil || addr.Address != v || len(v) > 254 {
		return "", fault.Validation("email", "email must be a valid email address")
	}
	return v, nil
}
