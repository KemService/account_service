package social

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/security"
)

var errSignedRequest = fault.New(fault.Invalid, fault.CodeInvalidRequest, "signed_request is invalid")

// FacebookDeletion kiểm tra signed_request của yêu cầu xóa dữ liệu và trả id người dùng Facebook.
// Vẫn nhận khi đăng nhập Facebook đang tắt vì dữ liệu cũ còn đó.
func (s *Service) FacebookDeletion(ctx context.Context, signedRequest string) (string, error) {
	cfg, err := s.get(ctx, Facebook)
	if err != nil {
		return "", err
	}
	if !cfg.HasSecret {
		return "", errDisabled
	}
	secret, err := security.Decrypt(s.key, Facebook, cfg.secretEnc)
	if err != nil {
		return "", unavailable(Facebook, err)
	}
	encoded, payload, ok := strings.Cut(signedRequest, ".")
	if !ok {
		return "", errSignedRequest
	}
	signature, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(encoded, "="))
	if err != nil {
		return "", errSignedRequest
	}
	// Chữ ký tính trên payload còn mã hóa.
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return "", errSignedRequest
	}
	var data struct {
		Algorithm string `json:"algorithm"`
		UserID    string `json:"user_id"`
	}
	if segment(strings.TrimRight(payload, "="), &data) != nil || !strings.EqualFold(data.Algorithm, "HMAC-SHA256") || data.UserID == "" {
		return "", errSignedRequest
	}
	return data.UserID, nil
}
