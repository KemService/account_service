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
