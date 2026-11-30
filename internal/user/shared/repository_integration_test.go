//go:build integration

package shared_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/shopping-cart-api/internal/testutil/dbtest"
	"github.com/ryanpzr/shopping-cart-api/internal/user/domain"
	"github.com/ryanpzr/shopping-cart-api/internal/user/shared"
)

var ctx = context.Background()

func TestIntegrationUser_CreateAndFind(t *testing.T) {
	repo := shared.NewRepository(dbtest.Tx(t))

	created, err := repo.Create(ctx, domain.User{Name: "Alice", Email: "alice@example.com", PasswordHash: "hash"})
	require.NoError(t, err)
	assert.NotZero(t, created.ID)
	assert.Equal(t, "client", created.Role, "the database default role")
	assert.Equal(t, "active", created.Status)
	assert.Nil(t, created.TimeoutUntil)

	byID, err := repo.FindByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "alice@example.com", byID.Email)
	assert.Equal(t, "hash", byID.PasswordHash)

	byEmail, err := repo.FindByEmail(ctx, "alice@example.com")
	require.NoError(t, err)
	assert.Equal(t, created.ID, byEmail.ID)
}

func TestIntegrationUser_NotFound(t *testing.T) {
	repo := shared.NewRepository(dbtest.Tx(t))

	_, err := repo.FindByID(ctx, 987654)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)

	_, err = repo.FindByEmail(ctx, "nobody@example.com")
	assert.ErrorIs(t, err, domain.ErrUserNotFound)

	_, err = repo.UpdateProfile(ctx, 987654, "x", "x@example.com")
	assert.ErrorIs(t, err, domain.ErrUserNotFound)

	_, err = repo.UpdateStatus(ctx, 987654, "banned", nil)
	assert.ErrorIs(t, err, domain.ErrUserNotFound)
}

func TestIntegrationUser_DuplicateEmailIsErrEmailTaken(t *testing.T) {
	tx := dbtest.Tx(t)
	repo := shared.NewRepository(tx)
	_, err := repo.Create(ctx, domain.User{Name: "A", Email: "taken@example.com", PasswordHash: "h"})
	require.NoError(t, err)
	other, err := repo.Create(ctx, domain.User{Name: "B", Email: "other@example.com", PasswordHash: "h"})
	require.NoError(t, err)

	err = dbtest.Attempt(t, tx, func() error {
		_, err := repo.Create(ctx, domain.User{Name: "C", Email: "taken@example.com", PasswordHash: "h"})
		return err
	})
	assert.ErrorIs(t, err, domain.ErrEmailTaken)

	err = dbtest.Attempt(t, tx, func() error {
		_, err := repo.UpdateProfile(ctx, other.ID, "B", "taken@example.com")
		return err
	})
	assert.ErrorIs(t, err, domain.ErrEmailTaken, "changing to someone else's email")

	_, err = repo.UpdateProfile(ctx, other.ID, "B2", "other@example.com")
	assert.NoError(t, err, "keeping your own email is not a conflict")
}

func TestIntegrationUser_UpdateProfile(t *testing.T) {
	repo := shared.NewRepository(dbtest.Tx(t))
	u, err := repo.Create(ctx, domain.User{Name: "Old", Email: "old@example.com", PasswordHash: "h"})
	require.NoError(t, err)

	updated, err := repo.UpdateProfile(ctx, u.ID, "New", "new@example.com")
	require.NoError(t, err)

	assert.Equal(t, "New", updated.Name)
	assert.Equal(t, "new@example.com", updated.Email)
	assert.Equal(t, "client", updated.Role, "role is not touched")
	assert.Equal(t, "active", updated.Status, "status is not touched")
}

func TestIntegrationUser_UpdateStatusSetsAndClearsTheTimeout(t *testing.T) {
	repo := shared.NewRepository(dbtest.Tx(t))
	u, err := repo.Create(ctx, domain.User{Name: "A", Email: "a@example.com", PasswordHash: "h"})
	require.NoError(t, err)
	until := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)

	timedOut, err := repo.UpdateStatus(ctx, u.ID, "timeout", &until)
	require.NoError(t, err)
	assert.Equal(t, "timeout", timedOut.Status)
	require.NotNil(t, timedOut.TimeoutUntil)
	assert.WithinDuration(t, until, *timedOut.TimeoutUntil, time.Second)

	active, err := repo.UpdateStatus(ctx, u.ID, "active", nil)
	require.NoError(t, err)
	assert.Equal(t, "active", active.Status)
	assert.Nil(t, active.TimeoutUntil)

	found, err := repo.FindByID(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, "active", found.Status)
}

func TestIntegrationUser_FindAllPaginatesInIDOrder(t *testing.T) {
	tx := dbtest.Tx(t)
	repo := shared.NewRepository(tx)
	var created []int
	for _, email := range []string{"one@example.com", "two@example.com", "three@example.com"} {
		created = append(created, dbtest.User(t, tx, email, "active", nil))
	}

	var before int
	require.NoError(t, tx.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&before))

	page, total, err := repo.FindAll(ctx, 2, 0)
	require.NoError(t, err)
	assert.Equal(t, before, total, "the total counts every user, not the page")
	assert.Len(t, page, 2)
	assert.Less(t, page[0].ID, page[1].ID, "ordered by id")

	last, _, err := repo.FindAll(ctx, 1, before-1)
	require.NoError(t, err)
	require.Len(t, last, 1)
	assert.Equal(t, created[len(created)-1], last[0].ID, "the last page ends with the newest user")

	beyond, _, err := repo.FindAll(ctx, 10, before+5)
	require.NoError(t, err)
	assert.Empty(t, beyond)
}
