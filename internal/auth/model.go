// Package auth đăng ký, đăng nhập và quản lý phiên người chơi.
package auth

import (
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
)

// Session là một thiết bị đang đăng nhập.
type Session struct {
	ID         string    `json:"id"`
	IP         string    `json:"ip"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Current    bool      `json:"current"`
}

// Identities là các cách đăng nhập của một người chơi.
type Identities struct {
	HasPassword bool     `json:"has_password"`
	Providers   []string `json:"providers"`
	IsGuest     bool     `json:"is_guest"`
}

// Tokens là cặp token trả cho client. ExpiresIn tính bằng giây.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

var (
	// ErrInvalidToken là token sai, hết hạn hoặc đã thu hồi.
	ErrInvalidToken = fault.New(fault.Unauthorized, fault.CodeInvalidToken, "session is invalid or expired")

	errIdentityInUse    = fault.New(fault.Conflict, fault.CodeIdentityInUse, "this account is already linked to another player")
	errIdentityMismatch = fault.New(fault.Unauthorized, fault.CodeSocialTokenInvalid, "this sign-in does not belong to your account")
	errAlreadyLinked    = fault.New(fault.Conflict, fault.CodeProviderAlreadyLinked, "you already linked an account of this provider")
	errLastMethod       = fault.New(fault.Conflict, fault.CodeLastLoginMethod, "you cannot remove your only sign-in method")

	errCredentials     = fault.New(fault.Unauthorized, fault.CodeInvalidCredentials, "invalid username or password")
	errCurrentPassword = fault.Validation("current_password", "current password is incorrect")
	errRateLimited     = fault.New(fault.TooMany, fault.CodeRateLimited, "too many attempts, try again later")
)
