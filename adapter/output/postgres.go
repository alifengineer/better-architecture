package output

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"better-arch/application/user"
	"better-arch/domain/entity"
)

type (
	UserRepoImpl struct {
		db *sql.DB
	}
)

func UserStoreManagerAdapter(db *sql.DB) *UserRepoImpl {
	return &UserRepoImpl{
		db: db,
	}
}

func (p *UserRepoImpl) CreateUser(ctx context.Context, u entity.User) error {
	query := `
		INSERT INTO users (id, username, email, password)
		VALUES ($1, $2, $3, $4)
	`

	_, err := p.db.ExecContext(ctx, query,
		u.ID, u.Username, u.Email, u.Password,
	)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

func (p *UserRepoImpl) GetUserByID(ctx context.Context, id string) (entity.User, error) {
	query := `
		SELECT id, username, email, password
		FROM users
		WHERE id = $1
	`

	var u entity.User
	err := p.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Username, &u.Email, &u.Password,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return entity.User{}, user.ErrUserNotFound
	}
	if err != nil {
		return entity.User{}, fmt.Errorf("select user: %w", err)
	}

	return u, nil
}
