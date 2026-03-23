package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/henilveira/linker/services/connection-service/internal/domain"
)

type PostgresConnectionRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresConnectionRepository(pool *pgxpool.Pool) *PostgresConnectionRepository {
	return &PostgresConnectionRepository{pool: pool}
}

func (r *PostgresConnectionRepository) CreateConnection(ctx context.Context, userA, userB, eventID uuid.UUID, uniqueHash string) (*domain.Connection, error) {
	query := `
		INSERT INTO connections (user_a, user_b, event_id, unique_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_a, user_b, event_id, unique_hash, created_at
	`

	var conn domain.Connection
	err := r.pool.QueryRow(ctx, query, userA, userB, eventID, uniqueHash).Scan(
		&conn.ID,
		&conn.UserA,
		&conn.UserB,
		&conn.EventID,
		&conn.UniqueHash,
		&conn.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			// Unique constraint violation — return the existing connection
			return r.getConnectionByHash(ctx, uniqueHash)
		}
		return nil, fmt.Errorf("failed to create connection: %w", err)
	}

	return &conn, nil
}

func (r *PostgresConnectionRepository) getConnectionByHash(ctx context.Context, uniqueHash string) (*domain.Connection, error) {
	query := `
		SELECT id, user_a, user_b, event_id, unique_hash, created_at
		FROM connections
		WHERE unique_hash = $1
	`

	var conn domain.Connection
	err := r.pool.QueryRow(ctx, query, uniqueHash).Scan(
		&conn.ID,
		&conn.UserA,
		&conn.UserB,
		&conn.EventID,
		&conn.UniqueHash,
		&conn.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get connection by hash: %w", err)
	}

	return &conn, nil
}

func (r *PostgresConnectionRepository) GetConnectionByID(ctx context.Context, id uuid.UUID) (*domain.Connection, error) {
	query := `
		SELECT id, user_a, user_b, event_id, unique_hash, created_at
		FROM connections
		WHERE id = $1
	`

	var conn domain.Connection
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&conn.ID,
		&conn.UserA,
		&conn.UserB,
		&conn.EventID,
		&conn.UniqueHash,
		&conn.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("connection not found")
		}
		return nil, fmt.Errorf("failed to get connection: %w", err)
	}

	return &conn, nil
}

func (r *PostgresConnectionRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Connection, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM connections WHERE user_a = $1 OR user_b = $1`
	err := r.pool.QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count connections: %w", err)
	}

	query := `
		SELECT id, user_a, user_b, event_id, unique_hash, created_at
		FROM connections
		WHERE user_a = $1 OR user_b = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list connections: %w", err)
	}
	defer rows.Close()

	var connections []domain.Connection
	for rows.Next() {
		var conn domain.Connection
		if err := rows.Scan(
			&conn.ID,
			&conn.UserA,
			&conn.UserB,
			&conn.EventID,
			&conn.UniqueHash,
			&conn.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan connection: %w", err)
		}
		connections = append(connections, conn)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating connections: %w", err)
	}

	if connections == nil {
		connections = []domain.Connection{}
	}

	return connections, total, nil
}

func (r *PostgresConnectionRepository) CreateRequest(ctx context.Context, req *domain.ConnectionRequest) error {
	query := `
		INSERT INTO connection_requests (id, from_user_id, to_user_id, event_id, status, shared_links, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.pool.Exec(ctx, query,
		req.ID,
		req.FromUserID,
		req.ToUserID,
		req.EventID,
		req.Status,
		req.SharedLinks,
		req.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create connection request: %w", err)
	}

	return nil
}

func (r *PostgresConnectionRepository) GetRequestByID(ctx context.Context, id uuid.UUID) (*domain.ConnectionRequest, error) {
	query := `
		SELECT id, from_user_id, to_user_id, event_id, status, shared_links, created_at, responded_at
		FROM connection_requests
		WHERE id = $1
	`

	var req domain.ConnectionRequest
	var respondedAt *time.Time
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&req.ID,
		&req.FromUserID,
		&req.ToUserID,
		&req.EventID,
		&req.Status,
		&req.SharedLinks,
		&req.CreatedAt,
		&respondedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("connection request not found")
		}
		return nil, fmt.Errorf("failed to get connection request: %w", err)
	}
	req.RespondedAt = respondedAt

	return &req, nil
}

func (r *PostgresConnectionRepository) UpdateRequestStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `
		UPDATE connection_requests
		SET status = $2, responded_at = now()
		WHERE id = $1
	`

	result, err := r.pool.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("failed to update connection request status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("connection request not found")
	}

	return nil
}

func (r *PostgresConnectionRepository) ListPendingRequests(ctx context.Context, userID uuid.UUID) ([]domain.ConnectionRequest, error) {
	query := `
		SELECT id, from_user_id, to_user_id, event_id, status, shared_links, created_at, responded_at
		FROM connection_requests
		WHERE to_user_id = $1 AND status = 'pending'
		ORDER BY created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list pending requests: %w", err)
	}
	defer rows.Close()

	var requests []domain.ConnectionRequest
	for rows.Next() {
		var req domain.ConnectionRequest
		var respondedAt *time.Time
		if err := rows.Scan(
			&req.ID,
			&req.FromUserID,
			&req.ToUserID,
			&req.EventID,
			&req.Status,
			&req.SharedLinks,
			&req.CreatedAt,
			&respondedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan connection request: %w", err)
		}
		req.RespondedAt = respondedAt
		requests = append(requests, req)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating connection requests: %w", err)
	}

	if requests == nil {
		requests = []domain.ConnectionRequest{}
	}

	return requests, nil
}

func (r *PostgresConnectionRepository) ConnectionExists(ctx context.Context, uniqueHash string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM connections WHERE unique_hash = $1)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, uniqueHash).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check connection existence: %w", err)
	}

	return exists, nil
}
