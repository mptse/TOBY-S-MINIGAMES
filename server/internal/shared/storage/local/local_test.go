package local

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/toby-minigames/server/internal/shared/storage"
)

var _ storage.BlobStorage = (*Storage)(nil)

func TestStorage_Lifecycle(t *testing.T) {
	ctx := context.Background()
	store, err := New(t.TempDir(), "http://localhost:8080/uploads/")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	payload := []byte("hello toby minigames")
	info, err := store.Put(ctx, "avatars/user-1.txt", bytes.NewReader(payload), &storage.PutOptions{
		ContentType: "text/plain",
		Metadata:    map[string]string{"owner": "user-1"},
	})
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	if info.Path != "avatars/user-1.txt" {
		t.Errorf("Path = %q, want %q", info.Path, "avatars/user-1.txt")
	}
	if info.URL != "http://localhost:8080/uploads/avatars/user-1.txt" {
		t.Errorf("URL = %q, want %q", info.URL, "http://localhost:8080/uploads/avatars/user-1.txt")
	}
	if info.Size != int64(len(payload)) {
		t.Errorf("Size = %d, want %d", info.Size, len(payload))
	}
	if info.ContentType != "text/plain" {
		t.Errorf("ContentType = %q, want %q", info.ContentType, "text/plain")
	}
	if info.ETag == "" {
		t.Error("ETag should not be empty")
	}
	if info.Metadata["owner"] != "user-1" {
		t.Errorf("Metadata[owner] = %q, want %q", info.Metadata["owner"], "user-1")
	}

	statInfo, err := store.Stat(ctx, "avatars/user-1.txt")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if statInfo.ETag != info.ETag || statInfo.Size != info.Size {
		t.Errorf("Stat() mismatch: got %+v, want %+v", statInfo, info)
	}

	rc, getInfo, err := store.Get(ctx, "avatars/user-1.txt")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	gotBytes, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if !bytes.Equal(gotBytes, payload) {
		t.Errorf("Get() body = %q, want %q", gotBytes, payload)
	}
	if getInfo.ContentType != "text/plain" {
		t.Errorf("Get() ContentType = %q, want %q", getInfo.ContentType, "text/plain")
	}

	signed, err := store.SignedURL(ctx, "avatars/user-1.txt", 5*time.Minute)
	if err != nil {
		t.Fatalf("SignedURL() error = %v", err)
	}
	if !strings.HasPrefix(signed, "http://localhost:8080/uploads/avatars/user-1.txt?expires=") {
		t.Errorf("SignedURL() = %q, unexpected format", signed)
	}

	if err := store.Delete(ctx, "avatars/user-1.txt"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := store.Stat(ctx, "avatars/user-1.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("Stat() after Delete = %v, want ErrNotFound", err)
	}
	if _, _, err := store.Get(ctx, "avatars/user-1.txt"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("Get() after Delete = %v, want ErrNotFound", err)
	}
}

func TestStorage_DefaultBaseDir(t *testing.T) {
	t.Chdir(t.TempDir())

	store, err := New("", "")
	if err != nil {
		t.Fatalf("New(\"\", \"\") error = %v", err)
	}
	if !strings.HasSuffix(store.baseDir, DefaultBaseDir) {
		t.Errorf("baseDir = %q, want suffix %q", store.baseDir, DefaultBaseDir)
	}
}

func TestStorage_Validation(t *testing.T) {
	store, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx := context.Background()
	if _, err := store.Put(ctx, "a.txt", nil, nil); err == nil {
		t.Error("Put() with nil reader expected error")
	}
	if _, err := store.Put(ctx, ".meta/secret.json", strings.NewReader("x"), nil); err == nil {
		t.Error("Put() targeting .meta expected error")
	}
	if _, err := store.Stat(ctx, ""); err == nil {
		t.Error("Stat() with empty path expected error")
	}
}

func TestStorage_SignedURLAndDeletePrefix(t *testing.T) {
	ctx := context.Background()
	store, err := New(t.TempDir(), "http://localhost:8080/uploads")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	store.WithSigningSecret("super-secret-signing-key")

	if _, err := store.Put(ctx, "games/trivia/v-100/index.html", strings.NewReader("<h1>1</h1>"), nil); err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	if _, err := store.Put(ctx, "games/trivia/v-100/js/main.js", strings.NewReader("console.log(1)"), nil); err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	signed, err := store.SignedURL(ctx, "games/trivia/v-100/index.html", 5*time.Minute)
	if err != nil {
		t.Fatalf("SignedURL() error = %v", err)
	}
	parsed, err := url.Parse(signed)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	exp := parsed.Query().Get("expires")
	sig := parsed.Query().Get("sig")
	if !store.VerifySignedURL("games/trivia/v-100/index.html", exp, sig) {
		t.Errorf("VerifySignedURL() = false for valid signature")
	}
	if store.VerifySignedURL("games/trivia/v-100/js/main.js", exp, sig) {
		t.Errorf("VerifySignedURL() = true for mismatched path")
	}

	if err := store.DeletePrefix(ctx, "games/trivia/v-100"); err != nil {
		t.Fatalf("DeletePrefix() error = %v", err)
	}
	if _, err := store.Stat(ctx, "games/trivia/v-100/index.html"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("Stat() after DeletePrefix = %v, want ErrNotFound", err)
	}
}
