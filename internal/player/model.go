// Package player quản lý hồ sơ người chơi và user_data theo game.
package player

import (
	"encoding/json"
	"time"
)

// Player là hồ sơ người chơi.
type Player struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	CreatedAt   time.Time `json:"created_at"`
	// EmailVerified cho biết người chơi đã chứng minh sở hữu email.
	EmailVerified bool `json:"email_verified"`
	// IsGuest là tài khoản chỉ đăng nhập bằng guest token.
	IsGuest bool `json:"is_guest"`
	// ArchivedAt là lúc bị lưu trữ do người chơi yêu cầu xóa; nil là đang hoạt động.
	ArchivedAt *time.Time `json:"-"`
}

// Archived là mốc thời gian của tài khoản lưu trữ. DeletableAt là lúc admin bắt đầu được xóa hẳn.
type Archived struct {
	ArchivedAt  time.Time `json:"archived_at"`
	DeletableAt time.Time `json:"deletable_at"`
}

// Filter lọc danh sách người chơi ở trang Admin; trường nil là không lọc.
type Filter struct {
	Search   string     // chuỗi con của username, tên hoặc email
	ID       string     // chuỗi con của id
	Name     string     // chuỗi con của username hoặc tên
	Email    string     // chuỗi con của email
	From, To *time.Time // ngày tạo trong khoảng [From, To)
	Only     []string   // chỉ lấy các id này; rỗng (khác nil) là không lấy ai
	Except   []string   // bỏ các id này
	Archived *bool      // chỉ tài khoản lưu trữ, hoặc chỉ tài khoản đang hoạt động
	// Deletable chỉ lấy tài khoản lưu trữ đủ lâu để xóa hẳn.
	Deletable bool
	// Guest chỉ lấy tài khoản khách.
	Guest bool
}

// Profile là phần người chơi tự sửa; trường nil giữ nguyên.
type Profile struct {
	DisplayName *string `json:"display_name"`
	Email       *string `json:"email"`
}

// GameData là user_data của người chơi trong một game.
type GameData struct {
	GameID    string          `json:"game_id"`
	UserData  json.RawMessage `json:"user_data"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// PlayedGame là một game người chơi đã có user_data.
type PlayedGame struct {
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	LastSavedAt time.Time `json:"last_saved_at"`
}

// Snapshot là user_data kèm version; chưa có dữ liệu là {} và version 0.
type Snapshot struct {
	UserData json.RawMessage `json:"user_data"`
	Version  int64           `json:"version"`
}

// DataFilter lọc danh sách user_data ở trang Admin; trường rỗng là không lọc.
type DataFilter struct {
	PlayerID string     // chỉ dữ liệu của người chơi này
	GameID   string     // chỉ dữ liệu của game này
	From, To *time.Time // ngày cập nhật trong khoảng [From, To)
}

// DataEntry là user_data kèm người chơi; ID ghép từ player_id và game_id.
type DataEntry struct {
	ID       string `json:"id"`
	PlayerID string `json:"player_id"`
	Username string `json:"username"`
	GameData
}
