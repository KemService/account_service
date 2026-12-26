package auth

import (
	"context"
	"time"

	"github.com/KemService/account_service/internal/platform/postgres"
)

// issueCode ghi mã mới; trả false nếu mã trước vừa được tạo trong khoảng cooldown.
func (s store) issueCode(ctx context.Context, playerID, purpose, email, hash string, ttl, cooldown time.Duration) (bool, error) {
	tag, err := s.db.Q(ctx).Exec(ctx,
		`INSERT INTO email_codes (player_id, purpose, email, code_hash, expires_at)
		 VALUES ($1,$2,$3,$4, now() + make_interval(secs => $5))
		 ON CONFLICT (player_id, purpose) DO UPDATE SET email=EXCLUDED.email, code_hash=EXCLUDED.code_hash,
		 attempts=0, expires_at=EXCLUDED.expires_at, created_at=now()
		 WHERE email_codes.created_at <= now() - make_interval(secs => $6)`,
		playerID, purpose, email, hash, ttl.Seconds(), cooldown.Seconds())
	return tag.RowsAffected() > 0, err
}

// attemptCode tăng số lần thử rồi trả email và băm của mã còn hiệu lực.
func (s store) attemptCode(ctx context.Context, playerID, purpose string, max int) (email, hash string, err error) {
	err = s.db.Q(ctx).QueryRow(ctx,
		`UPDATE email_codes SET attempts=attempts+1
		 WHERE player_id=$1 AND purpose=$2 AND expires_at > now() AND attempts < $3 RETURNING email, code_hash`,
		playerID, purpose, max).Scan(&email, &hash)
	if postgres.NoRows(err) {
		return "", "", errCode
	}
	return email, hash, err
}

// consumeCode xóa mã; mỗi mã chỉ dùng được một lần.
func (s store) consumeCode(ctx context.Context, playerID, purpose, hash string) error {
	tag, err := s.db.Q(ctx).Exec(ctx,
		`DELETE FROM email_codes WHERE player_id=$1 AND purpose=$2 AND code_hash=$3`, playerID, purpose, hash)
	if err == nil && tag.RowsAffected() == 0 {
		return errCode
	}
	return err
}

func (s store) deleteCodes(ctx context.Context, playerID string) error {
	_, err := s.db.Q(ctx).Exec(ctx, `DELETE FROM email_codes WHERE player_id=$1`, playerID)
	return err
}
