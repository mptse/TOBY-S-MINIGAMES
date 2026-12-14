package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	usersDomain "github.com/toby-minigames/server/internal/modules/users/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/security"
)

type stubPlayerRepo struct {
	players map[string]*usersDomain.Player
}

func newStubPlayerRepo() *stubPlayerRepo {
	return &stubPlayerRepo{players: make(map[string]*usersDomain.Player)}
}

func (r *stubPlayerRepo) Create(_ context.Context, player *usersDomain.Player) error {
	if _, exists := r.players[player.Nickname]; exists {
		return usersDomain.ErrNicknameTaken
	}
	r.players[player.Nickname] = player
	return nil
}

func (r *stubPlayerRepo) FindByID(_ context.Context, id uuid.UUID) (*usersDomain.Player, error) {
	for _, p := range r.players {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, usersDomain.ErrPlayerNotFound
}

func (r *stubPlayerRepo) FindByEmail(_ context.Context, email string) (*usersDomain.Player, error) {
	for _, p := range r.players {
		if p.Email == email {
			return p, nil
		}
	}
	return nil, usersDomain.ErrPlayerNotFound
}

func (r *stubPlayerRepo) ListForAdmin(_ context.Context, _ string, _ *usersDomain.PlayerRole, _, _ int) (*usersDomain.PlayerListResult, error) {
	return &usersDomain.PlayerListResult{Players: []*usersDomain.Player{}}, nil
}

func (r *stubPlayerRepo) ExistsByNickname(_ context.Context, canonicalNickname string) (bool, error) {
	_, exists := r.players[canonicalNickname]
	return exists, nil
}

func (r *stubPlayerRepo) Update(_ context.Context, player *usersDomain.Player) error {
	for k, existing := range r.players {
		if existing.ID == player.ID {
			delete(r.players, k)
			break
		}
	}
	if _, exists := r.players[player.Nickname]; exists {
		return usersDomain.ErrNicknameTaken
	}
	r.players[player.Nickname] = player
	return nil
}

func (r *stubPlayerRepo) UpdateFields(_ context.Context, id uuid.UUID, patch usersDomain.PlayerPatch) error {
	for k, existing := range r.players {
		if existing.ID != id {
			continue
		}
		if patch.Nickname != nil {
			if _, exists := r.players[*patch.Nickname]; exists && *patch.Nickname != k {
				return usersDomain.ErrNicknameTaken
			}
			delete(r.players, k)
			existing.Nickname = *patch.Nickname
			r.players[existing.Nickname] = existing
		}
		if patch.DisplayName != nil {
			existing.DisplayName = *patch.DisplayName
		}
		if patch.Bio != nil {
			v := *patch.Bio
			existing.Bio = &v
		}
		if patch.AvatarPath != nil {
			existing.AvatarPath = *patch.AvatarPath
		}
		if patch.Role != nil {
			existing.Role = *patch.Role
		}
		if patch.TokenVersion != nil {
			existing.TokenVersion = *patch.TokenVersion
		}
		return nil
	}
	return usersDomain.ErrPlayerNotFound
}

func newTestAuthService(repo usersDomain.PlayerRepository) (*AuthService, *security.JWTManager) {
	jwtMgr, _ := security.NewJWTManager("test-secret", 24)
	return NewAuthService(repo, jwtMgr), jwtMgr
}

func TestAuthService_Register_CanonicalUniquenessAndStyle(t *testing.T) {
	repo := newStubPlayerRepo()
	svc, _ := newTestAuthService(repo)
	ctx := context.Background()

	_, player, err := svc.Register(ctx, "toby@example.com", "secret123", "  Tóbý_Pro ")
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if player.DisplayName != "Tóbý_Pro" {
		t.Errorf("expected display_name %q, got %q", "Tóbý_Pro", player.DisplayName)
	}
	if player.Nickname != "toby_pro" {
		t.Errorf("expected canonical nickname %q, got %q", "toby_pro", player.Nickname)
	}

	// Intento con distinto estilo pero mismo canonical debe fallar con 409
	_, _, err = svc.Register(ctx, "other@example.com", "secret123", "ＴＯＢＹ_pro")
	var appErr *appErrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != appErrors.CodeConflict {
		t.Fatalf("expected conflict error, got %v", err)
	}

	// Intento con # manual debe fallar con 400
	_, _, err = svc.Register(ctx, "hash@example.com", "secret123", "Toby#1234")
	if !errors.As(err, &appErr) || appErr.Code != appErrors.CodeValidation {
		t.Fatalf("expected validation error for '#', got %v", err)
	}
}

func TestAuthService_Guest_AntiImpersonationAndClaims(t *testing.T) {
	repo := newStubPlayerRepo()
	svc, jwtMgr := newTestAuthService(repo)
	ctx := context.Background()

	if _, _, err := svc.Register(ctx, "juan@example.com", "secret123", "Juan"); err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}

	// Guest intentando usar nombre de registrado -> 409
	_, _, err := svc.Guest(ctx, "Ｊｕáｎ")
	var appErr *appErrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != appErrors.CodeConflict {
		t.Fatalf("expected conflict error when guest impersonates player, got %v", err)
	}

	// Guest con nombre libre -> recibe #xxxx y claims en JWT
	token, session, err := svc.Guest(ctx, "María")
	if err != nil {
		t.Fatalf("unexpected guest error: %v", err)
	}
	if !strings.HasPrefix(session.DisplayName, "María#") || !strings.HasPrefix(session.Nickname, "maria#") {
		t.Errorf("unexpected guest session names: display=%q canonical=%q", session.DisplayName, session.Nickname)
	}

	claims, err := jwtMgr.VerifyToken(token)
	if err != nil {
		t.Fatalf("failed to verify guest token: %v", err)
	}
	if claims.DisplayName != session.DisplayName || claims.Nickname != session.Nickname {
		t.Errorf("expected JWT claims to match guest session, got %+v", claims)
	}
}
