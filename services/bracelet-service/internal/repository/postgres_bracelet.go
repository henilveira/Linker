package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/henilveira/linker/services/bracelet-service/internal/domain"
)

type PostgresBraceletRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresBraceletRepository(pool *pgxpool.Pool) *PostgresBraceletRepository {
	return &PostgresBraceletRepository{pool: pool}
}

func (r *PostgresBraceletRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Bracelet, error) {
	query := `
		SELECT id, nfc_uid, otp_code, user_id, event_id, linked_at, status
		FROM bracelets
		WHERE id = $1
	`

	var b domain.Bracelet
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&b.ID,
		&b.NFCUID,
		&b.OTPCode,
		&b.UserID,
		&b.EventID,
		&b.LinkedAt,
		&b.Status,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("bracelet not found")
		}
		return nil, fmt.Errorf("failed to get bracelet: %w", err)
	}

	return &b, nil
}

func (r *PostgresBraceletRepository) GetByNFCUID(ctx context.Context, nfcUID string) (*domain.Bracelet, error) {
	query := `
		SELECT id, nfc_uid, otp_code, user_id, event_id, linked_at, status
		FROM bracelets
		WHERE nfc_uid = $1
	`

	var b domain.Bracelet
	err := r.pool.QueryRow(ctx, query, nfcUID).Scan(
		&b.ID,
		&b.NFCUID,
		&b.OTPCode,
		&b.UserID,
		&b.EventID,
		&b.LinkedAt,
		&b.Status,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("bracelet not found")
		}
		return nil, fmt.Errorf("failed to get bracelet by nfc_uid: %w", err)
	}

	return &b, nil
}

func (r *PostgresBraceletRepository) GetByOTP(ctx context.Context, otpCode string, eventID uuid.UUID) (*domain.Bracelet, error) {
	query := `
		SELECT id, nfc_uid, otp_code, user_id, event_id, linked_at, status
		FROM bracelets
		WHERE otp_code = $1 AND event_id = $2 AND status = 'available'
	`

	var b domain.Bracelet
	err := r.pool.QueryRow(ctx, query, otpCode, eventID).Scan(
		&b.ID,
		&b.NFCUID,
		&b.OTPCode,
		&b.UserID,
		&b.EventID,
		&b.LinkedAt,
		&b.Status,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("bracelet not found or not available")
		}
		return nil, fmt.Errorf("failed to get bracelet by otp: %w", err)
	}

	return &b, nil
}

func (r *PostgresBraceletRepository) Link(ctx context.Context, braceletID, userID, eventID uuid.UUID) error {
	query := `
		UPDATE bracelets
		SET user_id = $1, event_id = $2, linked_at = NOW(), status = 'linked'
		WHERE id = $3
	`

	result, err := r.pool.Exec(ctx, query, userID, eventID, braceletID)
	if err != nil {
		return fmt.Errorf("failed to link bracelet: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("bracelet not found")
	}

	return nil
}

func (r *PostgresBraceletRepository) Unlink(ctx context.Context, braceletID uuid.UUID) error {
	query := `
		UPDATE bracelets
		SET user_id = NULL, linked_at = NULL, status = 'available'
		WHERE id = $1
	`

	result, err := r.pool.Exec(ctx, query, braceletID)
	if err != nil {
		return fmt.Errorf("failed to unlink bracelet: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("bracelet not found")
	}

	return nil
}

func (r *PostgresBraceletRepository) Create(ctx context.Context, nfcUID, otpCode string, eventID uuid.UUID) (*domain.Bracelet, error) {
	query := `
		INSERT INTO bracelets (nfc_uid, otp_code, event_id, status)
		VALUES ($1, $2, $3, 'available')
		RETURNING id, nfc_uid, otp_code, user_id, event_id, linked_at, status
	`

	var b domain.Bracelet
	err := r.pool.QueryRow(ctx, query, nfcUID, otpCode, eventID).Scan(
		&b.ID,
		&b.NFCUID,
		&b.OTPCode,
		&b.UserID,
		&b.EventID,
		&b.LinkedAt,
		&b.Status,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create bracelet: %w", err)
	}

	return &b, nil
}
