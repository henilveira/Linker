package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/henilveira/linker/services/event-service/internal/domain"
)

type PostgresEventRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresEventRepository(pool *pgxpool.Pool) *PostgresEventRepository {
	return &PostgresEventRepository{pool: pool}
}

func (r *PostgresEventRepository) Create(ctx context.Context, input domain.CreateEventInput) (*domain.Event, error) {
	query := `
		INSERT INTO events (name, description, location, city, state, starts_at, ends_at, organizer_id, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'upcoming')
		RETURNING id, name, description, location, city, state, starts_at, ends_at, organizer_id, status, created_at
	`

	var event domain.Event
	err := r.pool.QueryRow(ctx, query,
		input.Name,
		input.Description,
		input.Location,
		input.City,
		input.State,
		input.StartsAt,
		input.EndsAt,
		input.OrganizerID,
	).Scan(
		&event.ID,
		&event.Name,
		&event.Description,
		&event.Location,
		&event.City,
		&event.State,
		&event.StartsAt,
		&event.EndsAt,
		&event.OrganizerID,
		&event.Status,
		&event.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	return &event, nil
}

func (r *PostgresEventRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	query := `
		SELECT id, name, description, location, city, state, starts_at, ends_at, organizer_id, status, created_at
		FROM events
		WHERE id = $1
	`

	var event domain.Event
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&event.ID,
		&event.Name,
		&event.Description,
		&event.Location,
		&event.City,
		&event.State,
		&event.StartsAt,
		&event.EndsAt,
		&event.OrganizerID,
		&event.Status,
		&event.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	return &event, nil
}

func (r *PostgresEventRepository) List(ctx context.Context, status string, limit, offset int) ([]domain.Event, int, error) {
	var total int
	var countQuery string
	var listQuery string

	if status != "" {
		countQuery = `SELECT COUNT(*) FROM events WHERE status = $1`
		err := r.pool.QueryRow(ctx, countQuery, status).Scan(&total)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to count events: %w", err)
		}

		listQuery = `
			SELECT id, name, description, location, city, state, starts_at, ends_at, organizer_id, status, created_at
			FROM events
			WHERE status = $1
			ORDER BY starts_at ASC
			LIMIT $2 OFFSET $3
		`

		rows, err := r.pool.Query(ctx, listQuery, status, limit, offset)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to list events: %w", err)
		}
		defer rows.Close()

		return scanEvents(rows, total)
	}

	countQuery = `SELECT COUNT(*) FROM events`
	err := r.pool.QueryRow(ctx, countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count events: %w", err)
	}

	listQuery = `
		SELECT id, name, description, location, city, state, starts_at, ends_at, organizer_id, status, created_at
		FROM events
		ORDER BY starts_at ASC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, listQuery, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()

	return scanEvents(rows, total)
}

func (r *PostgresEventRepository) ListByUser(ctx context.Context, userID uuid.UUID, status string) ([]domain.Event, error) {
	var query string
	var rows pgx.Rows
	var err error

	if status != "" {
		query = `
			SELECT e.id, e.name, e.description, e.location, e.city, e.state, e.starts_at, e.ends_at, e.organizer_id, e.status, e.created_at
			FROM events e
			INNER JOIN participants p ON e.id = p.event_id
			WHERE p.user_id = $1 AND e.status = $2
			ORDER BY e.starts_at ASC
		`
		rows, err = r.pool.Query(ctx, query, userID, status)
	} else {
		query = `
			SELECT e.id, e.name, e.description, e.location, e.city, e.state, e.starts_at, e.ends_at, e.organizer_id, e.status, e.created_at
			FROM events e
			INNER JOIN participants p ON e.id = p.event_id
			WHERE p.user_id = $1
			ORDER BY e.starts_at ASC
		`
		rows, err = r.pool.Query(ctx, query, userID)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to list user events: %w", err)
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		var event domain.Event
		if err := rows.Scan(
			&event.ID,
			&event.Name,
			&event.Description,
			&event.Location,
			&event.City,
			&event.State,
			&event.StartsAt,
			&event.EndsAt,
			&event.OrganizerID,
			&event.Status,
			&event.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating events: %w", err)
	}

	if events == nil {
		events = []domain.Event{}
	}

	return events, nil
}

func (r *PostgresEventRepository) JoinEvent(ctx context.Context, eventID, userID uuid.UUID) error {
	query := `
		INSERT INTO participants (event_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (event_id, user_id) DO NOTHING
	`

	_, err := r.pool.Exec(ctx, query, eventID, userID)
	if err != nil {
		return fmt.Errorf("failed to join event: %w", err)
	}

	return nil
}

func (r *PostgresEventRepository) GetParticipants(ctx context.Context, eventID uuid.UUID, limit, offset int) ([]domain.Participant, int, error) {
	var total int
	countQuery := `SELECT COUNT(*) FROM participants WHERE event_id = $1`
	err := r.pool.QueryRow(ctx, countQuery, eventID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count participants: %w", err)
	}

	query := `
		SELECT event_id, user_id, joined_at
		FROM participants
		WHERE event_id = $1
		ORDER BY joined_at ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, query, eventID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list participants: %w", err)
	}
	defer rows.Close()

	var participants []domain.Participant
	for rows.Next() {
		var p domain.Participant
		if err := rows.Scan(&p.EventID, &p.UserID, &p.JoinedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan participant: %w", err)
		}
		participants = append(participants, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating participants: %w", err)
	}

	if participants == nil {
		participants = []domain.Participant{}
	}

	return participants, total, nil
}

func (r *PostgresEventRepository) GetParticipantCount(ctx context.Context, eventID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM participants WHERE event_id = $1`

	var count int
	err := r.pool.QueryRow(ctx, query, eventID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count participants: %w", err)
	}

	return count, nil
}

func scanEvents(rows pgx.Rows, total int) ([]domain.Event, int, error) {
	var events []domain.Event
	for rows.Next() {
		var event domain.Event
		if err := rows.Scan(
			&event.ID,
			&event.Name,
			&event.Description,
			&event.Location,
			&event.City,
			&event.State,
			&event.StartsAt,
			&event.EndsAt,
			&event.OrganizerID,
			&event.Status,
			&event.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating events: %w", err)
	}

	if events == nil {
		events = []domain.Event{}
	}

	return events, total, nil
}
