package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/users/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

type stubAvatarChecker struct {
	owned map[string]bool
}

func (c *stubAvatarChecker) PlayerOwnsAvatar(_ context.Context, _ uuid.UUID, assetPath string) (bool, error) {
	return c.owned[assetPath], nil
}

func TestUserService_AvatarSecurityAndRoleRevocation(t *testing.T) {
	ctx := context.Background()
	player, err := domain.NewPlayer("sec@toby.dev", "hash", "SecUser")
	if err != nil {
		t.Fatalf("NewPlayer() error = %v", err)
	}

	repo := &stubPlayerRepo{players: map[uuid.UUID]*domain.Player{player.ID: player}}
	svc := NewUserService(repo, nil, nil).WithAvatarSecurity(&stubAvatarChecker{
		owned: map[string]bool{"avatar_toby_gold.png": true},
	}, nil)

	// Reject arbitrary external URL / javascript scheme
	badURL := "https://evil.example/avatar.png"
	if _, err := svc.UpdateProfile(ctx, player.ID, nil, nil, &badURL); err == nil {
		t.Error("expected error for external avatar_path")
	}

	jsURL := "javascript:alert(1)"
	if _, err := svc.UpdateProfile(ctx, player.ID, nil, nil, &jsURL); err == nil {
		t.Error("expected error for javascript: avatar_path")
	}

	// Reject unowned store avatar
	unowned := "avatar_toby_space.png"
	_, err = svc.UpdateProfile(ctx, player.ID, nil, nil, &unowned)
	var appErr *appErrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != appErrors.CodeForbidden {
		t.Fatalf("expected 403 FORBIDDEN for unowned avatar, got %v", err)
	}

	// Allow owned store avatar and default_avatar.png
	owned := "avatar_toby_gold.png"
	updated, err := svc.UpdateProfile(ctx, player.ID, nil, nil, &owned)
	if err != nil || updated.AvatarPath != owned {
		t.Fatalf("expected owned avatar update to succeed, got err=%v path=%q", err, updated.AvatarPath)
	}

	// Role change increments TokenVersion to invalidate prior JWTs
	prevVersion := updated.TokenVersion
	promoted, err := svc.UpdateRole(ctx, player.ID, "moderator")
	if err != nil {
		t.Fatalf("UpdateRole() error = %v", err)
	}
	if promoted.TokenVersion != prevVersion+1 {
		t.Errorf("TokenVersion = %d, want %d", promoted.TokenVersion, prevVersion+1)
	}
	unchanged, err := svc.UpdateRole(ctx, player.ID, "moderator")
	if err != nil {
		t.Fatalf("UpdateRole() with unchanged role error = %v", err)
	}
	if unchanged.TokenVersion != promoted.TokenVersion {
		t.Errorf("unchanged role must not revoke sessions: token version = %d, want %d", unchanged.TokenVersion, promoted.TokenVersion)
	}
}

func TestUserService_ListPlayersValidatesFiltersAndPagination(t *testing.T) {
	player, err := domain.NewPlayer("admin-list@toby.dev", "hash", "AdminList")
	if err != nil {
		t.Fatalf("NewPlayer() error = %v", err)
	}
	repo := &stubPlayerRepo{players: map[uuid.UUID]*domain.Player{player.ID: player}}
	service := NewUserService(repo, nil, nil)

	for _, test := range []struct {
		name   string
		search string
		role   string
		limit  int
		offset int
	}{
		{name: "unknown role", role: "owner", limit: 20},
		{name: "long search", search: strings.Repeat("a", maxAdminPlayerSearch+1), limit: 20},
		{name: "limit too large", limit: maxAdminPlayersLimit + 1},
		{name: "negative offset", limit: 20, offset: -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := service.ListPlayers(context.Background(), test.search, test.role, test.limit, test.offset)
			var appErr *appErrors.AppError
			if !errors.As(err, &appErr) || appErr.Code != appErrors.CodeValidation {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
}
