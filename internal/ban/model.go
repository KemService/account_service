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

// Filter lọc lịch sử ban ở trang Admin; trường rỗng là không lọc.
type Filter struct {
	PlayerID string     // chỉ lệnh ban của người chơi này
	GameID   string     // chỉ lệnh ban của game này
	Status   string     // active, lifted hoặc expired
	From, To *time.Time // ngày ban trong khoảng [From, To)
}

// Entry là một dòng lịch sử ban kèm username người chơi.
type Entry struct {
	Ban
	Username string `json:"username"`
}

// Notice là phần người chơi được biết.
type Notice struct {
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// Status là tình trạng ban người chơi tự xem; Ban nil khi không bị cấm.
type Status struct {
	Banned bool         `json:"banned"`
	Ban    *ScopeNotice `json:"ban"`
}

// ScopeNotice là Notice kèm phạm vi: account hoặc game.
type ScopeNotice struct {
	Scope string `json:"scope"`
	Notice
}

// GameNotice là lệnh cấm ở một game mà người chơi được biết.
type GameNotice struct {
	GameCode string `json:"game_code"`
	Name     string `json:"name"`
	Notice
}

// Overview là mọi lệnh cấm còn hiệu lực của người chơi; Account nil khi không bị ban toàn cục.
type Overview struct {
	Account *Notice      `json:"account"`
	Games   []GameNotice `json:"games"`
}

func (b Ban) notice() Notice { return Notice{Reason: b.Reason, ExpiresAt: b.ExpiresAt} }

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
		Kind: fault.Forbidden, Code: fault.CodeUserBanned,
		Message: scope + until + ". Reason: " + b.Reason,
		Data:    b.notice(),
	}
}
