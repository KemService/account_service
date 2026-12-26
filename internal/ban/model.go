// Package ban quản lý lệnh cấm toàn cục và theo game.
package ban

import (
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
)

// Ban là một lệnh cấm. GameID nil là toàn cục; ExpiresAt nil là vĩnh viễn.
type Ban struct {
	ID        string     `json:"id"`
	PlayerID  string     `json:"player_id"`
	GameID    *string    `json:"game_id"`
	Reason    string     `json:"reason"`
	Note      string     `json:"note"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy string     `json:"created_by"`
	LiftedAt  *time.Time `json:"lifted_at"`
	LiftedBy  string     `json:"lifted_by"`
	Active    bool       `json:"active"`
}

// Notice là phần người chơi được biết.
type Notice struct {
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// Error tạo lỗi USER_BANNED kèm lý do và thời hạn.
func (b Ban) Error() *fault.Error {
	until := "permanently"
	if b.ExpiresAt != nil {
		until = "until " + b.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC")
	}
	scope := "Your account is banned "
	if b.GameID != nil {
		scope = "You are banned from this game "
	}
	return &fault.Error{
		Kind: fault.Forbidden, Code: "USER_BANNED",
		Message: scope + until + ". Reason: " + b.Reason,
		Data:    Notice{Reason: b.Reason, ExpiresAt: b.ExpiresAt},
	}
}
