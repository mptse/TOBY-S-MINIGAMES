package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/users/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type recordedExec struct {
	query string
	args  []any
}

type stubExecResult int64

func (r stubExecResult) LastInsertId() (int64, error) { return 0, nil }
func (r stubExecResult) RowsAffected() (int64, error) { return int64(r), nil }

type stubConnPool struct {
	rowsAffected int64
	execs        []recordedExec
}

func (p *stubConnPool) PrepareContext(_ context.Context, _ string) (*sql.Stmt, error) {
	return nil, errors.New("not implemented")
}

func (p *stubConnPool) ExecContext(_ context.Context, query string, args ...any) (sql.Result, error) {
	p.execs = append(p.execs, recordedExec{query: query, args: args})
	return stubExecResult(p.rowsAffected), nil
}

func (p *stubConnPool) QueryContext(_ context.Context, _ string, _ ...any) (*sql.Rows, error) {
	return nil, errors.New("not implemented")
}

func (p *stubConnPool) QueryRowContext(_ context.Context, _ string, _ ...any) *sql.Row {
	return nil
}

func newTestPlayerRepoWithPool(t *testing.T, rowsAffected int64) (*PostgresPlayerRepository, *stubConnPool) {
	t.Helper()
	pool := &stubConnPool{rowsAffected: rowsAffected}
	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 pool,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		DisableAutomaticPing:   true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatalf("gorm.Open() error = %v", err)
	}
	return NewPostgresPlayerRepository(db), pool
}

func TestPostgresPlayerRepository_UpdateDoesNotOverwriteProgressOrCredentials(t *testing.T) {
	repo, pool := newTestPlayerRepoWithPool(t, 1)
	player, err := domain.NewPlayer("player@toby.dev", "hashed", "TobyUser")
	if err != nil {
		t.Fatalf("NewPlayer() error = %v", err)
	}
	player.Exp = 999
	player.Tobycoin = 500

	if err := repo.Update(context.Background(), player); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if len(pool.execs) != 1 {
		t.Fatalf("expected 1 SQL exec, got %d", len(pool.execs))
	}

	sqlQuery := strings.ToLower(pool.execs[0].query)
	if !strings.HasPrefix(sqlQuery, "update \"players\"") {
		t.Fatalf("expected UPDATE players statement, got: %s", pool.execs[0].query)
	}
	for _, forbidden := range []string{"\"exp\"", "\"tobycoin\"", "\"email\"", "\"password\""} {
		if strings.Contains(sqlQuery, forbidden) {
			t.Errorf("Update() SQL must not touch %s, got: %s", forbidden, pool.execs[0].query)
		}
	}
}

func TestPostgresPlayerRepository_UpdateFieldsOnlyTouchesPatchedColumns(t *testing.T) {
	repo, pool := newTestPlayerRepoWithPool(t, 1)
	id := uuid.New()

	if err := repo.UpdateFields(context.Background(), id, domain.PlayerPatch{}); err != nil {
		t.Fatalf("empty UpdateFields() error = %v", err)
	}
	if len(pool.execs) != 0 {
		t.Fatalf("expected 0 SQL execs for empty patch, got %d", len(pool.execs))
	}

	avatar := "https://cdn.example/avatars/a.png"
	if err := repo.UpdateFields(context.Background(), id, domain.PlayerPatch{AvatarPath: &avatar}); err != nil {
		t.Fatalf("UpdateFields(AvatarPath) error = %v", err)
	}
	if len(pool.execs) != 1 {
		t.Fatalf("expected 1 SQL exec, got %d", len(pool.execs))
	}

	sqlQuery := strings.ToLower(pool.execs[0].query)
	if !strings.Contains(sqlQuery, "\"avatar_path\"") {
		t.Errorf("expected avatar_path in UPDATE SQL, got: %s", pool.execs[0].query)
	}
	for _, untouched := range []string{"\"role\"", "\"nickname\"", "\"display_name\"", "\"bio\"", "\"exp\"", "\"tobycoin\""} {
		if strings.Contains(sqlQuery, untouched) {
			t.Errorf("avatar-only patch must not touch %s, got: %s", untouched, pool.execs[0].query)
		}
	}
}

func TestPostgresPlayerRepository_UpdateFieldsNotFound(t *testing.T) {
	repo, _ := newTestPlayerRepoWithPool(t, 0)
	role := domain.RoleModerator

	err := repo.UpdateFields(context.Background(), uuid.New(), domain.PlayerPatch{Role: &role})
	if !errors.Is(err, domain.ErrPlayerNotFound) {
		t.Fatalf("expected ErrPlayerNotFound, got %v", err)
	}
}
