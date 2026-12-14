package application

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/users/domain"
	"github.com/toby-minigames/server/internal/shared/storage"
	localstorage "github.com/toby-minigames/server/internal/shared/storage/local"
)

type stubPlayerRepo struct {
	players map[uuid.UUID]*domain.Player
}

func (r *stubPlayerRepo) Create(_ context.Context, p *domain.Player) error {
	r.players[p.ID] = p
	return nil
}

func (r *stubPlayerRepo) FindByID(_ context.Context, id uuid.UUID) (*domain.Player, error) {
	p, ok := r.players[id]
	if !ok {
		return nil, domain.ErrPlayerNotFound
	}
	return p, nil
}

func (r *stubPlayerRepo) FindByEmail(_ context.Context, _ string) (*domain.Player, error) {
	return nil, domain.ErrPlayerNotFound
}

func (r *stubPlayerRepo) ListForAdmin(_ context.Context, _ string, _ *domain.PlayerRole, _, _ int) (*domain.PlayerListResult, error) {
	return &domain.PlayerListResult{Players: []*domain.Player{}}, nil
}

func (r *stubPlayerRepo) ExistsByNickname(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func (r *stubPlayerRepo) Update(_ context.Context, p *domain.Player) error {
	r.players[p.ID] = p
	return nil
}

func (r *stubPlayerRepo) UpdateFields(_ context.Context, id uuid.UUID, patch domain.PlayerPatch) error {
	p, ok := r.players[id]
	if !ok {
		return domain.ErrPlayerNotFound
	}
	if patch.Nickname != nil {
		p.Nickname = *patch.Nickname
	}
	if patch.DisplayName != nil {
		p.DisplayName = *patch.DisplayName
	}
	if patch.Bio != nil {
		v := *patch.Bio
		p.Bio = &v
	}
	if patch.AvatarPath != nil {
		p.AvatarPath = *patch.AvatarPath
	}
	if patch.Role != nil {
		p.Role = *patch.Role
	}
	if patch.TokenVersion != nil {
		p.TokenVersion = *patch.TokenVersion
	}
	return nil
}

func samplePNG() []byte {
	// Minimal valid PNG header + IHDR + IEND bytes for http.DetectContentType
	return []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E,
		0x44, 0xAE, 0x42, 0x60, 0x82,
	}
}

func TestAvatarService_UploadAvatar(t *testing.T) {
	ctx := context.Background()
	store, err := localstorage.New(t.TempDir(), "http://localhost:8080/uploads")
	if err != nil {
		t.Fatalf("localstorage.New() error = %v", err)
	}

	player, err := domain.NewPlayer("avatar@toby.dev", "hash", "AvatarUser")
	if err != nil {
		t.Fatalf("NewPlayer() error = %v", err)
	}

	repo := &stubPlayerRepo{players: map[uuid.UUID]*domain.Player{player.ID: player}}
	svc := NewAvatarService(repo, store)

	pngBytes := samplePNG()
	updated, err := svc.UploadAvatar(ctx, player.ID, bytes.NewReader(pngBytes), int64(len(pngBytes)))
	if err != nil {
		t.Fatalf("UploadAvatar() error = %v", err)
	}

	if !strings.HasPrefix(updated.AvatarPath, "http://localhost:8080/uploads/avatars/") {
		t.Fatalf("AvatarPath = %q, want prefix http://localhost:8080/uploads/avatars/", updated.AvatarPath)
	}

	firstBlob := ExtractAvatarBlobPath(updated.AvatarPath)
	if _, err := store.Stat(ctx, firstBlob); err != nil {
		t.Fatalf("Stat(%q) error = %v", firstBlob, err)
	}

	// Second upload should delete the first avatar
	updated2, err := svc.UploadAvatar(ctx, player.ID, bytes.NewReader(pngBytes), int64(len(pngBytes)))
	if err != nil {
		t.Fatalf("second UploadAvatar() error = %v", err)
	}
	secondBlob := ExtractAvatarBlobPath(updated2.AvatarPath)
	if secondBlob == firstBlob {
		t.Log("same millisecond timestamp; skipping old blob deletion assertion")
	} else {
		if _, err := store.Stat(ctx, firstBlob); !errors.Is(err, storage.ErrNotFound) {
			t.Errorf("old avatar %q still exists or unexpected error: %v", firstBlob, err)
		}
	}
}

func TestAvatarService_Validation(t *testing.T) {
	ctx := context.Background()
	store, err := localstorage.New(t.TempDir(), "")
	if err != nil {
		t.Fatalf("localstorage.New() error = %v", err)
	}

	player, _ := domain.NewPlayer("val@toby.dev", "hash", "ValUser")
	repo := &stubPlayerRepo{players: map[uuid.UUID]*domain.Player{player.ID: player}}
	svc := NewAvatarService(repo, store)

	if _, err := svc.UploadAvatar(ctx, player.ID, strings.NewReader("plain text"), 10); err == nil {
		t.Error("expected validation error for text/plain")
	}
	if _, err := svc.UploadAvatar(ctx, player.ID, bytes.NewReader(samplePNG()), MaxAvatarBytes+1); err == nil {
		t.Error("expected validation error for oversized file")
	}
	if _, err := svc.UploadAvatar(ctx, player.ID, nil, 0); err == nil {
		t.Error("expected validation error for empty file")
	}
}
