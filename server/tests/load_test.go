package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	httpserver "github.com/toby-minigames/server/internal/infrastructure/http"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	gamesInfra "github.com/toby-minigames/server/internal/modules/games/infrastructure"
	"github.com/toby-minigames/server/internal/shared/database"
	"github.com/toby-minigames/server/internal/shared/security"
	localstorage "github.com/toby-minigames/server/internal/shared/storage/local"
)

func TestLoad_50ConcurrentStorageAndStatic(t *testing.T) {
	const workers = 50

	uploadDir := t.TempDir()
	store, err := localstorage.New(uploadDir, "/uploads")
	if err != nil {
		t.Fatalf("localstorage.New() error = %v", err)
	}

	ctx := context.Background()
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			blobPath := fmt.Sprintf("games/load-%d/asset.txt", idx)
			payload := fmt.Appendf(nil, "payload-%d", idx)
			if _, err := store.Put(ctx, blobPath, bytes.NewReader(payload), nil); err != nil {
				errs <- fmt.Errorf("worker %d Put: %w", idx, err)
				return
			}
			rc, _, err := store.Get(ctx, blobPath)
			if err != nil {
				errs <- fmt.Errorf("worker %d Get: %w", idx, err)
				return
			}
			_ = rc.Close()
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestLoad_50ConcurrentUsers(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping 50-user DB load test")
	}

	db, err := database.NewConnection(dsn, "test", database.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}

	jwtMgr, err := security.NewJWTManager("load-test-secret", 24)
	if err != nil {
		t.Fatalf("failed creating jwt manager: %v", err)
	}

	uploadDir := t.TempDir()
	store, err := localstorage.New(uploadDir, "/uploads")
	if err != nil {
		t.Fatalf("failed creating local storage: %v", err)
	}
	router := httpserver.NewRouterWithStorage(db, jwtMgr, "test", store, uploadDir)

	ctx := context.Background()
	gameSlug := "load-" + uuid.New().String()[:8]
	game, err := gamesDomain.NewGame("Load Game", gameSlug, "Juego de prueba de carga", "load_thumb.png")
	if err != nil {
		t.Fatalf("NewGame() error = %v", err)
	}
	if err := gamesInfra.NewPostgresGameRepository(db).Create(ctx, game); err != nil {
		t.Fatalf("seed game error = %v", err)
	}

	const totalUsers = 50
	var wg sync.WaitGroup
	errs := make(chan error, totalUsers)
	latencies := make(chan time.Duration, totalUsers)

	for i := range totalUsers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			start := time.Now()
			suffix := fmt.Sprintf("%s_%d", uuid.New().String()[:6], idx)

			rec, env := doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
				"email":    "load_" + suffix + "@example.com",
				"password": "password123",
				"nickname": "Load_" + suffix,
			}, "")
			if rec.Code != http.StatusCreated || !env.Success {
				errs <- fmt.Errorf("user %d register status=%d body=%s", idx, rec.Code, rec.Body.String())
				return
			}

			var reg struct {
				Token string `json:"token"`
			}
			_ = json.Unmarshal(env.Data, &reg)

			rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/games", nil, "")
			if rec.Code != http.StatusOK {
				errs <- fmt.Errorf("user %d GET /games status=%d", idx, rec.Code)
				return
			}

			rec, _ = doJSONRequest(t, router, http.MethodPost, "/api/v1/scores", map[string]any{
				"game_slug": gameSlug,
				"score":     100 + idx,
			}, reg.Token)
			if rec.Code != http.StatusCreated {
				errs <- fmt.Errorf("user %d POST /scores status=%d", idx, rec.Code)
				return
			}

			rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/rankings/global", nil, "")
			if rec.Code != http.StatusOK {
				errs <- fmt.Errorf("user %d GET /rankings/global status=%d", idx, rec.Code)
				return
			}

			latencies <- time.Since(start)
		}(i)
	}

	wg.Wait()
	close(errs)
	close(latencies)

	for err := range errs {
		t.Error(err)
	}

	var durs []time.Duration
	for d := range latencies {
		durs = append(durs, d)
	}
	if len(durs) > 0 {
		sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
		p50 := durs[len(durs)/2]
		p95 := durs[(len(durs)*95)/100]
		t.Logf("50 concurrent users completed: p50=%s p95=%s max=%s", p50, p95, durs[len(durs)-1])
	}
}
