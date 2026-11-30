package shared

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"

	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/pkg/database"
)

// DBTX is satisfied by both *sql.DB and *sql.Tx, so the repository can run
// inside a transaction owned by the caller.
type DBTX = database.DBTX

// PostgreSQL error code for unique_violation.
const pgUniqueViolation = "23505"

// emailConstraint is the name PostgreSQL gives the UNIQUE constraint of users.email
// (db/migrations/001_create_users.sql).
const emailConstraint = "users_email_key"

// Repository only talks to the database. It returns domain.ErrUserNotFound when
// no user matches, domain.ErrEmailTaken when the email is already used, and wraps
// every other error with context; mapping errors to application responses is
// the usecase's job.
type Repository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
	FindByID(ctx context.Context, id int) (*domain.User, error)
	FindAll(ctx context.Context, limit, offset int) ([]domain.User, int, error)
	UpdateProfile(ctx context.Context, id int, name, email string) (domain.User, error)
	UpdateStatus(ctx context.Context, id int, status string, timeoutUntil *time.Time) (domain.User, error)
}

type repository struct {
	db DBTX
}

func NewRepository(db DBTX) Repository {
	return &repository{db: db}
}

func wrap(op string, err error) error {
	return fmt.Errorf("user repository: %s: %w", op, err)
}

// fromWrite maps the errors a write can produce to the domain errors.
func fromWrite(op string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrUserNotFound
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == pgUniqueViolation && pqErr.Constraint == emailConstraint {
		return domain.ErrEmailTaken
	}
	return wrap(op, err)
}

func (r *repository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := r.db.QueryRowContext(ctx, queryFindByEmail, email).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash,
		&u.Role, &u.Status, &u.TimeoutUntil,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, wrap("find by email", err)
	}
	return &u, nil
}

func (r *repository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	err := r.db.QueryRowContext(ctx, queryCreate, user.Name, user.Email, user.PasswordHash).Scan(
		&user.ID, &user.Name, &user.Email,
		&user.Role, &user.Status,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, fromWrite("create", err)
	}
	return user, nil
}

func (r *repository) FindByID(ctx context.Context, id int) (*domain.User, error) {
	var u domain.User
	err := r.db.QueryRowContext(ctx, queryFindByID, id).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash,
		&u.Role, &u.Status, &u.TimeoutUntil,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, wrap("find by id", err)
	}
	return &u, nil
}

func (r *repository) FindAll(ctx context.Context, limit, offset int) ([]domain.User, int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, queryCountAll).Scan(&total); err != nil {
		return nil, 0, wrap("count", err)
	}

	rows, err := r.db.QueryContext(ctx, queryFindAll, limit, offset)
	if err != nil {
		return nil, 0, wrap("find all", err)
	}
	defer func() { _ = rows.Close() }()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(
			&u.ID, &u.Name, &u.Email, &u.PasswordHash,
			&u.Role, &u.Status, &u.TimeoutUntil,
			&u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, 0, wrap("scan", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, wrap("rows", err)
	}

	return users, total, nil
}

func (r *repository) UpdateProfile(ctx context.Context, id int, name, email string) (domain.User, error) {
	var u domain.User
	err := r.db.QueryRowContext(ctx, queryUpdateProfile, name, email, id).Scan(
		&u.ID, &u.Name, &u.Email,
		&u.Role, &u.Status,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, fromWrite("update profile", err)
	}
	return u, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id int, status string, timeoutUntil *time.Time) (domain.User, error) {
	var u domain.User
	err := r.db.QueryRowContext(ctx, queryUpdateStatus, status, timeoutUntil, id).Scan(
		&u.ID, &u.Name, &u.Email,
		&u.Role, &u.Status, &u.TimeoutUntil,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, fromWrite("update status", err)
	}
	return u, nil
}
