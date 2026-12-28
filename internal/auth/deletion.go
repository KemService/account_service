package auth

import (
	"context"
	"errors"
	"slices"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/internal/player"
	"github.com/KemService/account_service/internal/social"
)

// DeletionRequest là phần xác nhận của người chơi khi xóa tài khoản.
type DeletionRequest struct {
	CurrentPassword string `json:"current_password"`
	Provider        string `json:"provider"`
	Token           string `json:"token"`
	// AuthorizationCode là mã mới của Apple, dùng để thu hồi token.
	AuthorizationCode string `json:"authorization_code"`
	// GuestToken xác nhận tài khoản khách.
	GuestToken string `json:"guest_token"`
}

// DeletionResult là mốc thời gian lưu trữ. AppleRevoked cho biết đã thu hồi token Apple.
type DeletionResult struct {
	player.Archived
	AppleRevoked bool `json:"apple_revoked"`
}

// RequestDeletion xác nhận lại danh tính rồi lưu trữ tài khoản và đăng xuất mọi thiết bị.
func (s *Service) RequestDeletion(ctx context.Context, playerID string, req DeletionRequest) (DeletionResult, error) {
	var result DeletionResult
	if err := s.limitIP(ctx); err != nil {
		return result, err
	}
	if req.AuthorizationCode != "" && req.Provider != social.Apple {
		return result, fault.Validation("authorization_code", "authorization_code is only used with Apple")
	}
	hash, err := s.store.passwordHash(ctx, playerID)
	if err != nil {
		return result, err
	}
	methods, err := s.store.methods(ctx, playerID, false)
	if err != nil {
		return result, err
	}
	if slices.Contains(methods, providerGuest) {
		owner, err := s.store.playerByIdentity(ctx, providerGuest, security.HashToken(req.GuestToken))
		if err != nil {
			return result, err
		}
		if owner != playerID {
			return result, fault.Validation("guest_token", "guest_token is incorrect")
		}
		result.Archived, err = s.archive(ctx, playerID)
		return result, err
	}
	if hash != "" {
		if err := s.checkPassword(ctx, playerID, req.CurrentPassword); err != nil {
			return result, err
		}
	} else if req.Provider == "" {
		return result, fault.Validation("provider", "sign in again with a linked account to confirm")
	}
	// Không có mật khẩu thì token mới của provider là bằng chứng duy nhất.
	if hash == "" || req.AuthorizationCode != "" {
		identity, err := s.social.Verify(ctx, req.Provider, req.Token)
		if err != nil {
			return result, err
		}
		owner, err := s.store.playerByIdentity(ctx, req.Provider, identity.Subject)
		if err != nil {
			return result, err
		}
		if owner != playerID {
			return result, errIdentityMismatch
		}
		// Gọi Apple trước và ngoài transaction: Apple lỗi thì tài khoản còn nguyên để thử lại.
		if req.AuthorizationCode != "" {
			if result.AppleRevoked, err = s.social.RevokeApple(ctx, identity, req.AuthorizationCode); err != nil {
				return result, err
			}
		}
	}
	result.Archived, err = s.archive(ctx, playerID)
	return result, err
}

func (s *Service) archive(ctx context.Context, playerID string) (player.Archived, error) {
	var archived player.Archived
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		var err error
		if archived, err = s.players.Archive(ctx, playerID); err != nil {
			return err
		}
		return s.store.deleteExcept(ctx, playerID, "")
	})
	return archived, err
}

// FacebookDeletion xử lý yêu cầu xóa dữ liệu do Facebook gửi và trả mã xác nhận.
// Còn cách đăng nhập khác thì chỉ gỡ Facebook. Người bị ban luôn được lưu trữ để không thoát lệnh ban.
func (s *Service) FacebookDeletion(ctx context.Context, signedRequest string) (string, error) {
	subject, err := s.social.FacebookDeletion(ctx, signedRequest)
	if err != nil {
		return "", err
	}
	random, err := security.NewToken()
	if err != nil {
		return "", err
	}
	// Phần hex của băm để mã chỉ gồm chữ và số.
	code := security.HashToken(random)[:32]
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		playerID, err := s.store.playerByIdentity(ctx, social.Facebook, subject)
		if err != nil {
			return err
		}
		if playerID == "" {
			return s.store.addDeletion(ctx, code, "")
		}
		// Khóa người chơi trước credentials, cùng thứ tự với đổi mật khẩu. Đã lưu trữ vẫn xử lý tiếp.
		err = s.players.LockForUpdate(ctx, playerID)
		var archived *fault.Error
		if err != nil && !(errors.As(err, &archived) && archived.Code == fault.CodeAccountArchived) {
			return err
		}
		methods, err := s.store.methods(ctx, playerID, true)
		if err != nil {
			return err
		}
		err = s.bans.CheckAccount(ctx, playerID)
		var banned *fault.Error
		if err != nil && !errors.As(err, &banned) {
			return err
		}
		if len(methods) > 1 && banned == nil {
			if err := s.store.deleteIdentity(ctx, playerID, social.Facebook); err != nil {
				return err
			}
			return s.store.addDeletion(ctx, code, "")
		}
		if _, err := s.archive(ctx, playerID); err != nil {
			return err
		}
		return s.store.addDeletion(ctx, code, playerID)
	})
	return code, err
}

// Trạng thái của một yêu cầu xóa dữ liệu.
const (
	deletionCompleted = "Completed"
	deletionPending   = "Pending"
	deletionCancelled = "Cancelled"
)

// DeletionStatus trả trạng thái của yêu cầu theo mã xác nhận.
func (s *Service) DeletionStatus(ctx context.Context, code string) (string, error) {
	playerID, err := s.store.deletionPlayer(ctx, code)
	if err != nil {
		return "", err
	}
	if playerID == "" {
		return deletionCompleted, nil
	}
	p, err := s.players.Get(ctx, playerID)
	var missing *fault.Error
	switch {
	case errors.As(err, &missing) && missing.Kind == fault.NotFound:
		return deletionCompleted, nil // vừa bị xóa hẳn
	case err != nil:
		return "", err
	case p.ArchivedAt == nil:
		return deletionCancelled, nil
	}
	return deletionPending, nil
}
