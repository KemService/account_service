package player

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // Nhận ảnh PNG.
	"io"
	"net/http"
	"time"

	"golang.org/x/image/draw"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
)

const (
	maxAvatarBytes  = 2 << 20 // file gửi lên
	maxAvatarSource = 2048    // cạnh dài nhất của ảnh gửi lên
	maxAvatarSize   = 256     // cạnh dài nhất của ảnh lưu
	avatarQuality   = 85
	avatarsPerHour  = 20
)

// avatarSlots giới hạn số ảnh xử lý đồng thời vì mỗi ảnh giải mã tốn tới vài chục MB.
var avatarSlots = make(chan struct{}, 2)

func errAvatar(message string) error { return fault.Validation("avatar", message) }

// avatarJPEG thu ảnh JPEG hoặc PNG vào khung maxAvatarSize, giữ tỉ lệ và không phóng to.
// Luôn mã hóa lại để bỏ metadata và nội dung lạ trong file.
func avatarJPEG(ctx context.Context, data []byte) ([]byte, error) {
	// Đọc kích thước trước khi giải mã để ảnh nén độc hại không chiếm bộ nhớ.
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return nil, errAvatar("avatar must be a JPEG or PNG image")
	}
	if cfg.Width > maxAvatarSource || cfg.Height > maxAvatarSource {
		return nil, errAvatar("avatar must be at most 2048x2048 pixels")
	}
	select {
	case avatarSlots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-avatarSlots }()

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errAvatar("avatar must be a JPEG or PNG image")
	}
	width, height := fitAvatar(src.Bounds().Dx(), src.Bounds().Dy())
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	// JPEG không có trong suốt nên lót nền trắng.
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: avatarQuality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// fitAvatar trả kích thước lớn nhất nằm trong khung mà giữ tỉ lệ; ảnh nhỏ hơn khung giữ nguyên.
func fitAvatar(width, height int) (int, int) {
	long := max(width, height)
	if long <= maxAvatarSize {
		return width, height
	}
	scale := func(v int) int { return max(1, (v*maxAvatarSize+long/2)/long) }
	return scale(width), scale(height)
}

func (s store) avatar(ctx context.Context, playerID string) ([]byte, error) {
	var data []byte
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT image FROM player_avatars WHERE player_id=$1`, playerID).Scan(&data)
	if postgres.NoRows(err) {
		return nil, fault.Missing("avatar")
	}
	return data, err
}

func (s store) saveAvatar(ctx context.Context, playerID string, data []byte) error {
	_, err := s.db.Q(ctx).Exec(ctx, `INSERT INTO player_avatars (player_id, image) VALUES ($1,$2)
		ON CONFLICT (player_id) DO UPDATE SET image=EXCLUDED.image, updated_at=now()`, playerID, data)
	return err
}

func (s store) deleteAvatar(ctx context.Context, playerID string) error {
	_, err := s.db.Q(ctx).Exec(ctx, `DELETE FROM player_avatars WHERE player_id=$1`, playerID)
	return err
}

// Avatar trả ảnh JPEG của người chơi; chưa có trả NOT_FOUND.
func (s *Service) Avatar(ctx context.Context, playerID string) ([]byte, error) {
	return s.store.avatar(ctx, playerID)
}

// SetAvatar chuẩn hóa ảnh gửi lên rồi thay ảnh cũ.
func (s *Service) SetAvatar(ctx context.Context, playerID string, data []byte) error {
	if s.limiter.Hit("avatar:"+playerID, time.Hour) > avatarsPerHour {
		return fault.New(fault.TooMany, fault.CodeRateLimited, "too many avatar uploads, try again later")
	}
	if len(data) > maxAvatarBytes {
		return errAvatar("avatar must be at most 2 MB")
	}
	normalized, err := avatarJPEG(ctx, data)
	if err != nil {
		return err
	}
	return s.store.saveAvatar(ctx, playerID, normalized)
}

// RemoveAvatar gỡ ảnh; chưa có ảnh thì không làm gì.
func (s *Service) RemoveAvatar(ctx context.Context, playerID string) error {
	return s.store.deleteAvatar(ctx, playerID)
}

// writeAvatar trả ảnh dạng file, không bọc envelope.
func (s *Service) writeAvatar(w http.ResponseWriter, r *http.Request, playerID string) {
	data, err := s.Avatar(r.Context(), playerID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data) // Lỗi ghi là client đã ngắt kết nối.
}

func (s *Service) registerAvatar(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /api/v1/me/avatar", guard(func(w http.ResponseWriter, r *http.Request) {
		s.writeAvatar(w, r, httpx.ActorFrom(r.Context()).ID)
	}))
	mux.HandleFunc("PUT /api/v1/me/avatar", guard(func(w http.ResponseWriter, r *http.Request) {
		// Đọc dư một byte để nhận ra file quá lớn.
		data, err := io.ReadAll(io.LimitReader(r.Body, maxAvatarBytes+1))
		if err != nil {
			err = fault.New(fault.Invalid, fault.CodeInvalidRequest, "request body could not be read")
		} else {
			err = s.SetAvatar(r.Context(), httpx.ActorFrom(r.Context()).ID, data)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))
	mux.HandleFunc("DELETE /api/v1/me/avatar", guard(func(w http.ResponseWriter, r *http.Request) {
		if err := s.RemoveAvatar(r.Context(), httpx.ActorFrom(r.Context()).ID); err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))
}

// registerAdminAvatar gắn route xem ảnh cho trang Admin.
func (s *Service) registerAdminAvatar(mux *http.ServeMux, guard httpx.Guard) {
	mux.HandleFunc("GET /api/admin/players/{id}/avatar", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		s.writeAvatar(w, r, id)
	}))
}
