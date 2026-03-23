package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/henilveira/linker/services/user-service/internal/domain"
)

type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{pool: pool}
}

func (r *PostgresUserRepository) Create(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	query := `
		INSERT INTO users (id, name, email, company, role, provider, provider_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		RETURNING id, name, email, company, role, avatar_url, provider, provider_id, created_at, updated_at
	`

	id := uuid.New()
	var user domain.User
	var company, role, avatarURL *string

	err := r.pool.QueryRow(ctx, query,
		id,
		input.Name,
		input.Email,
		input.Company,
		input.Role,
		input.Provider,
		input.ProviderID,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&company,
		&role,
		&avatarURL,
		&user.Provider,
		&user.ProviderID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("user with this email or provider ID already exists")
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if company != nil {
		user.Company = *company
	}
	if role != nil {
		user.Role = *role
	}
	if avatarURL != nil {
		user.AvatarURL = *avatarURL
	}

	return &user, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, name, email, company, role, avatar_url, provider, provider_id, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user domain.User
	var company, role, avatarURL *string

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&company,
		&role,
		&avatarURL,
		&user.Provider,
		&user.ProviderID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if company != nil {
		user.Company = *company
	}
	if role != nil {
		user.Role = *role
	}
	if avatarURL != nil {
		user.AvatarURL = *avatarURL
	}

	return &user, nil
}

func (r *PostgresUserRepository) GetByProviderID(ctx context.Context, provider, providerID string) (*domain.User, error) {
	query := `
		SELECT id, name, email, company, role, avatar_url, provider, provider_id, created_at, updated_at
		FROM users
		WHERE provider = $1 AND provider_id = $2
	`

	var user domain.User
	var company, role, avatarURL *string

	err := r.pool.QueryRow(ctx, query, provider, providerID).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&company,
		&role,
		&avatarURL,
		&user.Provider,
		&user.ProviderID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by provider: %w", err)
	}

	if company != nil {
		user.Company = *company
	}
	if role != nil {
		user.Role = *role
	}
	if avatarURL != nil {
		user.AvatarURL = *avatarURL
	}

	return &user, nil
}

func (r *PostgresUserRepository) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	if input.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *input.Name)
		argIndex++
	}
	if input.Company != nil {
		setClauses = append(setClauses, fmt.Sprintf("company = $%d", argIndex))
		args = append(args, *input.Company)
		argIndex++
	}
	if input.Role != nil {
		setClauses = append(setClauses, fmt.Sprintf("role = $%d", argIndex))
		args = append(args, *input.Role)
		argIndex++
	}

	if len(setClauses) == 0 {
		return r.GetByID(ctx, id)
	}

	setClauses = append(setClauses, "updated_at = NOW()")

	query := fmt.Sprintf(`
		UPDATE users
		SET %s
		WHERE id = $%d
		RETURNING id, name, email, company, role, avatar_url, provider, provider_id, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIndex)

	args = append(args, id)

	var user domain.User
	var company, role, avatarURL *string

	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&company,
		&role,
		&avatarURL,
		&user.Provider,
		&user.ProviderID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	if company != nil {
		user.Company = *company
	}
	if role != nil {
		user.Role = *role
	}
	if avatarURL != nil {
		user.AvatarURL = *avatarURL
	}

	return &user, nil
}

func (r *PostgresUserRepository) GetSocialLinks(ctx context.Context, userID uuid.UUID) ([]domain.SocialLink, error) {
	query := `
		SELECT id, user_id, platform, value, visible
		FROM user_social_links
		WHERE user_id = $1 AND visible = true
		ORDER BY platform ASC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get social links: %w", err)
	}
	defer rows.Close()

	var links []domain.SocialLink
	for rows.Next() {
		var link domain.SocialLink
		if err := rows.Scan(&link.ID, &link.UserID, &link.Platform, &link.Value, &link.Visible); err != nil {
			return nil, fmt.Errorf("failed to scan social link: %w", err)
		}
		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating social links: %w", err)
	}

	if links == nil {
		links = []domain.SocialLink{}
	}

	return links, nil
}

func (r *PostgresUserRepository) SetSocialLinks(ctx context.Context, userID uuid.UUID, links []domain.SocialLink) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "DELETE FROM user_social_links WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to delete existing social links: %w", err)
	}

	if len(links) > 0 {
		insertQuery := `
			INSERT INTO user_social_links (id, user_id, platform, value, visible)
			VALUES ($1, $2, $3, $4, $5)
		`
		for _, link := range links {
			linkID := link.ID
			if linkID == uuid.Nil {
				linkID = uuid.New()
			}
			_, err = tx.Exec(ctx, insertQuery, linkID, userID, link.Platform, link.Value, link.Visible)
			if err != nil {
				return fmt.Errorf("failed to insert social link: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
