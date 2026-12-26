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
