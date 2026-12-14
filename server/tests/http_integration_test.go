package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	httpserver "github.com/toby-minigames/server/internal/infrastructure/http"
	economyDomain "github.com/toby-minigames/server/internal/modules/economy/domain"
	economyInfra "github.com/toby-minigames/server/internal/modules/economy/infrastructure"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	gamesInfra "github.com/toby-minigames/server/internal/modules/games/infrastructure"
	scoresInfra "github.com/toby-minigames/server/internal/modules/scores/infrastructure"
	usersDomain "github.com/toby-minigames/server/internal/modules/users/domain"
	usersInfra "github.com/toby-minigames/server/internal/modules/users/infrastructure"
	"github.com/toby-minigames/server/internal/shared/database"
	"github.com/toby-minigames/server/internal/shared/security"
	localstorage "github.com/toby-minigames/server/internal/shared/storage/local"
)

type apiEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func doJSONRequest(t *testing.T, handler http.Handler, method, path string, body any, token string) (*httptest.ResponseRecorder, apiEnvelope) {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("failed encoding request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var env apiEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("failed decoding response JSON (%d %s): %v; body=%s", rec.Code, path, err, rec.Body.String())
	}

	return rec, env
}

func TestHTTPIntegration_AuthUsersAndGames(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping HTTP integration test")
	}

	db, err := database.NewConnection(dsn, "development", database.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("failed connecting to PostgreSQL: %v", err)
	}

	jwtMgr, err := security.NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("failed creating JWT manager: %v", err)
	}

	router := httpserver.NewRouter(db, jwtMgr, "development")

	suffix := uuid.NewString()[:8]
	email := fmt.Sprintf("http_test_%s@example.com", suffix)
	gameSlug := fmt.Sprintf("http-game-%s", suffix)

	// Seed a temporary game for catalog & subprofile tests
	gameRepo := gamesInfra.NewPostgresGameRepository(db)
	profileRepo := usersInfra.NewPostgresGameProfileRepository(db)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	testGame, err := gamesDomain.NewGame("HTTP Test Game", gameSlug, "Catalog test game", "thumb.png")
	if err != nil {
		t.Fatalf("failed creating game entity: %v", err)
	}
	if err := gameRepo.Create(ctx, testGame); err != nil {
		t.Fatalf("failed persisting test game: %v", err)
	}

	var createdPlayerID uuid.UUID
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		if createdPlayerID != uuid.Nil {
			db.WithContext(cleanCtx).Where("player_id = ? AND game_id = ?", createdPlayerID, testGame.ID).Delete(&usersInfra.GameProfileModel{})
			db.WithContext(cleanCtx).Where("player_id = ?", createdPlayerID).Delete(&usersInfra.PlayerModel{})
		}
		db.WithContext(cleanCtx).Where("game_id = ?", testGame.ID).Delete(&gamesInfra.GameModel{})
	})

	// 1. Guest session creation & Forbidden check on /users/me
	rec, env := doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/guest", nil, "")
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 for guest, got %d (%s)", rec.Code, rec.Body.String())
	}
	var guestData struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &guestData)

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me", nil, guestData.Token)
	if rec.Code != http.StatusForbidden || env.Error == nil || env.Error.Code != "FORBIDDEN" {
		t.Fatalf("expected 403 FORBIDDEN for guest on /users/me, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Register new player & duplicate email conflict
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": "example123",
		"nickname": "HttpTester",
	}, "")
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 for register, got %d (%s)", rec.Code, rec.Body.String())
	}

	var regData struct {
		Token  string `json:"token"`
		Player struct {
			PlayerID uuid.UUID `json:"player_id"`
		} `json:"player"`
	}
	_ = json.Unmarshal(env.Data, &regData)
	createdPlayerID = regData.Player.PlayerID

	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": "example123",
		"nickname": "Duplicate",
	}, "")
	if rec.Code != http.StatusConflict || env.Error == nil || env.Error.Code != "CONFLICT" {
		t.Fatalf("expected 409 CONFLICT for duplicate email, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. Login with registered credentials
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": "example123",
	}, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for login, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Get & Update /users/me
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me", nil, regData.Token)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /users/me, got %d", rec.Code)
	}

	rec, env = doJSONRequest(t, router, http.MethodPatch, "/api/v1/users/me", map[string]string{
		"nickname": "UpdatedTester",
		"bio":      "Testing bio",
	}, regData.Token)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for PATCH /users/me, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 5. Subprofile GET /users/me/games/:slug (after seeding subprofile)
	gp, _ := usersDomain.NewGameProfile(createdPlayerID, testGame.ID)
	gp.HighestScore = 999
	gp.GameData = map[string]any{"level": float64(5)}
	if err := profileRepo.Upsert(ctx, gp); err != nil {
		t.Fatalf("failed seeding game profile: %v", err)
	}

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me/games/"+gameSlug, nil, regData.Token)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /users/me/games/%s, got %d (%s)", gameSlug, rec.Code, rec.Body.String())
	}

	// 6. Games catalog & detail
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games", nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /games, got %d", rec.Code)
	}

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games/"+gameSlug, nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /games/%s, got %d", gameSlug, rec.Code)
	}

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games/non-existent-slug", nil, "")
	if rec.Code != http.StatusNotFound || env.Error == nil || env.Error.Code != "NOT_FOUND" {
		t.Fatalf("expected 404 NOT_FOUND for unknown slug, got %d", rec.Code)
	}
}

func TestHTTPIntegration_CatalogAndCategories(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping catalog HTTP integration test")
	}

	db, err := database.NewConnection(dsn, "development", database.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("failed connecting to PostgreSQL: %v", err)
	}

	jwtMgr, err := security.NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("failed creating JWT manager: %v", err)
	}

	router := httpserver.NewRouter(db, jwtMgr, "development")

	// 1. List all categories (expects seeded categories ordered alphabetically)
	rec, env := doJSONRequest(t, router, http.MethodGet, "/api/v1/categories", nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /categories, got %d (%s)", rec.Code, rec.Body.String())
	}
	var catData struct {
		Categories []struct {
			CategorySlug string `json:"category_slug"`
		} `json:"categories"`
	}
	_ = json.Unmarshal(env.Data, &catData)
	if len(catData.Categories) < 3 {
		t.Fatalf("expected at least 3 seeded categories, got %d", len(catData.Categories))
	}

	// 2. Unfiltered catalog vs filtered by ?category=memoria
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games", nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /games, got %d", rec.Code)
	}

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games?category=memoria", nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /games?category=memoria, got %d (%s)", rec.Code, rec.Body.String())
	}
	var filteredData struct {
		Games []struct {
			NameSlug string `json:"name_slug"`
		} `json:"games"`
	}
	_ = json.Unmarshal(env.Data, &filteredData)
	if len(filteredData.Games) == 0 || filteredData.Games[0].NameSlug != "memory" {
		t.Fatalf("expected 'memory' game for category=memoria, got %+v", filteredData.Games)
	}

	// 3. Existing category without games returns [] (200 OK), unknown category returns 404
	emptySlug := "empty-cat-" + uuid.NewString()[:8]
	catRepo := gamesInfra.NewPostgresCategoryRepository(db)
	emptyCat, _ := gamesDomain.NewCategory("Empty Category", emptySlug, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := catRepo.Create(ctx, emptyCat); err != nil {
		t.Fatalf("failed creating temporary empty category: %v", err)
	}
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		db.WithContext(cleanCtx).Where("category_id = ?", emptyCat.ID).Delete(&gamesInfra.CategoryModel{})
	})

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games?category="+emptySlug, nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 with empty list for existing category without games, got %d (%s)", rec.Code, rec.Body.String())
	}
	if string(env.Data) != `{"games":[]}` {
		t.Fatalf("expected {\"games\":[]}, got %s", string(env.Data))
	}

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games?category=non-existent-cat", nil, "")
	if rec.Code != http.StatusNotFound || env.Error == nil || env.Error.Code != "NOT_FOUND" {
		t.Fatalf("expected 404 NOT_FOUND for unknown category, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Game detail /games/trivia includes associated categories
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games/trivia", nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for GET /games/trivia, got %d (%s)", rec.Code, rec.Body.String())
	}
	var detailData struct {
		NameSlug   string `json:"name_slug"`
		Categories []struct {
			CategorySlug string `json:"category_slug"`
		} `json:"categories"`
	}
	_ = json.Unmarshal(env.Data, &detailData)
	if detailData.NameSlug != "trivia" || len(detailData.Categories) < 2 {
		t.Fatalf("expected trivia with >= 2 categories, got %+v", detailData)
	}
}

func TestHTTPIntegration_ScoresAndRankings(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping scores and rankings HTTP integration test")
	}

	db, err := database.NewConnection(dsn, "development", database.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("failed connecting to PostgreSQL: %v", err)
	}

	jwtMgr, err := security.NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("failed creating JWT manager: %v", err)
	}

	router := httpserver.NewRouter(db, jwtMgr, "development")

	// Seed a temporary active game so rankings test is isolated from existing seed data
	suffix := uuid.NewString()[:8]
	gameSlug := "rank-game-" + suffix
	gameRepo := gamesInfra.NewPostgresGameRepository(db)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tempGame, err := gamesDomain.NewGame("Rank Test Game", gameSlug, "Temporary game for rankings", "thumb.png")
	if err != nil {
		t.Fatalf("failed creating game entity: %v", err)
	}
	if err := gameRepo.Create(ctx, tempGame); err != nil {
		t.Fatalf("failed persisting temp game: %v", err)
	}

	var playerOneID, playerTwoID uuid.UUID
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		for _, pid := range []uuid.UUID{playerOneID, playerTwoID} {
			if pid != uuid.Nil {
				db.WithContext(cleanCtx).Where("player_id = ?", pid).Delete(&scoresInfra.MatchHistoryModel{})
				db.WithContext(cleanCtx).Where("player_id = ?", pid).Delete(&usersInfra.GameProfileModel{})
				db.WithContext(cleanCtx).Where("player_id = ?", pid).Delete(&usersInfra.PlayerModel{})
			}
		}
		db.WithContext(cleanCtx).Where("game_id = ?", tempGame.ID).Delete(&gamesInfra.GameModel{})
	})

	// 1. Guest score returns 200 with persisted=false, and negative score returns 400
	_, env := doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/guest", nil, "")
	var guestAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &guestAuth)

	rec, env := doJSONRequest(t, router, http.MethodPost, "/api/v1/scores", map[string]any{
		"game_slug": gameSlug,
		"score":     -5,
	}, guestAuth.Token)
	if rec.Code != http.StatusBadRequest || env.Error == nil || env.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected 400 VALIDATION_ERROR for negative score, got %d (%s)", rec.Code, rec.Body.String())
	}

	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/scores", map[string]any{
		"game_slug": gameSlug,
		"score":     500,
	}, guestAuth.Token)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 OK for guest score, got %d (%s)", rec.Code, rec.Body.String())
	}
	var guestScore struct {
		Persisted bool `json:"persisted"`
	}
	_ = json.Unmarshal(env.Data, &guestScore)
	if guestScore.Persisted {
		t.Fatal("expected guest score persisted=false")
	}

	rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me/matches", nil, guestAuth.Token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 FORBIDDEN for guest on /users/me/matches, got %d", rec.Code)
	}

	// 2. Register two players and record scores
	registerPlayer := func(name string) (uuid.UUID, string) {
		_, regEnv := doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
			"email":    fmt.Sprintf("%s_%s@example.com", name, suffix),
			"password": "example123",
			"nickname": name,
		}, "")
		var data struct {
			Token  string `json:"token"`
			Player struct {
				PlayerID uuid.UUID `json:"player_id"`
			} `json:"player"`
		}
		_ = json.Unmarshal(regEnv.Data, &data)
		return data.Player.PlayerID, data.Token
	}

	var tokenOne, tokenTwo string
	playerOneID, tokenOne = registerPlayer("Alice_" + suffix)
	playerTwoID, tokenTwo = registerPlayer("Bob_" + suffix)

	clientMatchID := uuid.NewString()
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/scores", map[string]any{
		"game_slug":       gameSlug,
		"game_mode":       "timed",
		"score":           2500,
		"game_data":       map[string]any{"level": 4},
		"client_match_id": clientMatchID,
	}, tokenOne)
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 for player 1 score, got %d (%s)", rec.Code, rec.Body.String())
	}
	var p1Res struct {
		Persisted     bool `json:"persisted"`
		TotalExp      int  `json:"total_exp"`
		TotalTobycoin int  `json:"total_tobycoin"`
		HighestScore  int  `json:"highest_score"`
		MatchesPlayed int  `json:"matches_played"`
	}
	_ = json.Unmarshal(env.Data, &p1Res)
	if !p1Res.Persisted || p1Res.TotalExp != 250 || p1Res.TotalTobycoin != 50 || p1Res.HighestScore != 2500 || p1Res.MatchesPlayed != 1 {
		t.Fatalf("unexpected player 1 score result: %+v", p1Res)
	}

	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/scores", map[string]any{
		"game_slug":       gameSlug,
		"game_mode":       "timed",
		"score":           3000,
		"client_match_id": clientMatchID,
	}, tokenOne)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for replayed score, got %d (%s)", rec.Code, rec.Body.String())
	}
	var replayedScore struct {
		Score         int `json:"score"`
		TotalExp      int `json:"total_exp"`
		TotalTobycoin int `json:"total_tobycoin"`
		HighestScore  int `json:"highest_score"`
		MatchesPlayed int `json:"matches_played"`
	}
	if err := json.Unmarshal(env.Data, &replayedScore); err != nil {
		t.Fatalf("failed decoding replayed score response: %v", err)
	}
	if replayedScore.Score != 2500 || replayedScore.TotalExp != 250 || replayedScore.TotalTobycoin != 50 ||
		replayedScore.HighestScore != 2500 || replayedScore.MatchesPlayed != 1 {
		t.Fatalf("replayed score changed recorded results: %+v", replayedScore)
	}

	rec, _ = doJSONRequest(t, router, http.MethodPost, "/api/v1/scores", map[string]any{
		"game_slug": gameSlug,
		"game_mode": "standard",
		"score":     900,
	}, tokenTwo)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for player 2 score, got %d", rec.Code)
	}

	// 3. Verify filtered /users/me/matches
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me/matches?game="+gameSlug+"&mode=timed", nil, tokenOne)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for /users/me/matches, got %d (%s)", rec.Code, rec.Body.String())
	}
	var matchList struct {
		Matches []struct {
			ScoreObtained int `json:"score_obtained"`
		} `json:"matches"`
	}
	_ = json.Unmarshal(env.Data, &matchList)
	if len(matchList.Matches) != 1 || matchList.Matches[0].ScoreObtained != 2500 {
		t.Fatalf("expected 1 filtered match with score=2500, got %+v", matchList.Matches)
	}

	// 4. Verify rankings ordering (all & daily) and global rankings
	for _, period := range []string{"all", "daily", "weekly"} {
		rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/rankings/"+gameSlug+"?period="+period, nil, "")
		if rec.Code != http.StatusOK || !env.Success {
			t.Fatalf("expected 200 for /rankings/%s?period=%s, got %d (%s)", gameSlug, period, rec.Code, rec.Body.String())
		}
		var rankData struct {
			Rankings []struct {
				Rank     int       `json:"rank"`
				PlayerID uuid.UUID `json:"player_id"`
				Score    int       `json:"score"`
			} `json:"rankings"`
		}
		_ = json.Unmarshal(env.Data, &rankData)
		if len(rankData.Rankings) != 2 || rankData.Rankings[0].PlayerID != playerOneID || rankData.Rankings[1].PlayerID != playerTwoID {
			t.Fatalf("unexpected ranking order for period=%s: %+v", period, rankData.Rankings)
		}
	}

	rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/rankings?period=all&limit=10", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for global /rankings, got %d", rec.Code)
	}
}

func TestHTTPIntegration_StoreAndInventory(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping HTTP integration test")
	}

	db, err := database.NewConnection(dsn, "development", database.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("failed connecting to PostgreSQL: %v", err)
	}

	jwtMgr, err := security.NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("failed creating JWT manager: %v", err)
	}

	router := httpserver.NewRouter(db, jwtMgr, "development")
	suffix := uuid.NewString()[:8]

	gameRepo := gamesInfra.NewPostgresGameRepository(db)
	itemRepo := economyInfra.NewPostgresItemRepository(db)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	gameSlug := fmt.Sprintf("store-game-%s", suffix)
	testGame, err := gamesDomain.NewGame("Store Test Game", gameSlug, "Store test game", "thumb.png")
	if err != nil {
		t.Fatalf("failed creating game entity: %v", err)
	}
	if err := gameRepo.Create(ctx, testGame); err != nil {
		t.Fatalf("failed persisting test game: %v", err)
	}

	avatarAsset := fmt.Sprintf("avatar_test_%s.png", suffix)
	avatarItem, err := economyDomain.NewItem(
		"Avatar Test "+suffix,
		"Test avatar reward",
		"avatar",
		30,
		nil,
		map[string]any{"asset_path": avatarAsset},
	)
	if err != nil {
		t.Fatalf("failed creating avatar item: %v", err)
	}
	if err := itemRepo.Create(ctx, avatarItem); err != nil {
		t.Fatalf("failed persisting avatar item: %v", err)
	}

	frameItem, err := economyDomain.NewItem(
		"Frame Test "+suffix,
		"Test frame reward",
		"frame",
		200,
		nil,
		map[string]any{"color": "#FFD700"},
	)
	if err != nil {
		t.Fatalf("failed creating frame item: %v", err)
	}
	if err := itemRepo.Create(ctx, frameItem); err != nil {
		t.Fatalf("failed persisting frame item: %v", err)
	}

	var playerID uuid.UUID
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanCancel()
		if playerID != uuid.Nil {
			db.WithContext(cleanCtx).Where("player_id = ?", playerID).Delete(&economyInfra.InventoryModel{})
			db.WithContext(cleanCtx).Where("player_id = ?", playerID).Delete(&scoresInfra.MatchHistoryModel{})
			db.WithContext(cleanCtx).Where("player_id = ?", playerID).Delete(&usersInfra.GameProfileModel{})
			db.WithContext(cleanCtx).Where("player_id = ?", playerID).Delete(&usersInfra.PlayerModel{})
		}
		db.WithContext(cleanCtx).Where("item_id IN ?", []uuid.UUID{avatarItem.ID, frameItem.ID}).Delete(&economyInfra.ItemModel{})
		db.WithContext(cleanCtx).Where("game_id = ?", testGame.ID).Delete(&gamesInfra.GameModel{})
	})

	// 1. Guest access is forbidden on purchase, inventory, and equip endpoints
	rec, env := doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/guest", nil, "")
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 for guest auth, got %d (%s)", rec.Code, rec.Body.String())
	}
	var guestAuth struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &guestAuth)

	for _, check := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/users/me/inventory", nil},
		{http.MethodPost, "/api/v1/store/purchase", map[string]string{"item_id": avatarItem.ID.String()}},
		{http.MethodPatch, "/api/v1/users/me/inventory/" + avatarItem.ID.String() + "/equip", map[string]bool{"equip": true}},
	} {
		rec, env = doJSONRequest(t, router, check.method, check.path, check.body, guestAuth.Token)
		if rec.Code != http.StatusForbidden || env.Error == nil || env.Error.Code != "FORBIDDEN" {
			t.Fatalf("expected 403 FORBIDDEN for guest on %s %s, got %d (%s)", check.method, check.path, rec.Code, rec.Body.String())
		}
	}

	// 2. Public store listing & category filter
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/store/items?category=avatar", nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for /store/items?category=avatar, got %d (%s)", rec.Code, rec.Body.String())
	}
	var storeList struct {
		Items []struct {
			ItemID        uuid.UUID `json:"item_id"`
			CategoriaSlug string    `json:"categoria_slug"`
		} `json:"items"`
	}
	_ = json.Unmarshal(env.Data, &storeList)
	foundAvatar := false
	for _, it := range storeList.Items {
		if it.CategoriaSlug != "avatar" {
			t.Fatalf("expected only avatar category items, got %q", it.CategoriaSlug)
		}
		if it.ItemID == avatarItem.ID {
			foundAvatar = true
		}
	}
	if !foundAvatar {
		t.Fatalf("expected seeded avatar item %s in /store/items?category=avatar", avatarItem.ID)
	}

	// 3. Register player (0 tobycoins) and attempt purchase -> INSUFFICIENT_FUNDS
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    fmt.Sprintf("store_%s@example.com", suffix),
		"password": "example",
		"nickname": "StoreTester",
	}, "")
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 for register, got %d (%s)", rec.Code, rec.Body.String())
	}
	var regData struct {
		Token  string `json:"token"`
		Player struct {
			PlayerID uuid.UUID `json:"player_id"`
		} `json:"player"`
	}
	_ = json.Unmarshal(env.Data, &regData)
	playerID = regData.Player.PlayerID
	token := regData.Token

	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/store/purchase", map[string]string{
		"item_id": avatarItem.ID.String(),
	}, token)
	if rec.Code != http.StatusConflict || env.Error == nil || env.Error.Code != "INSUFFICIENT_FUNDS" {
		t.Fatalf("expected 409 INSUFFICIENT_FUNDS, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Earn 50 tobycoins from a match, then purchase avatar item (price 30)
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/scores", map[string]any{
		"game_slug": gameSlug,
		"game_mode": "standard",
		"score":     2500,
	}, token)
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 for score, got %d (%s)", rec.Code, rec.Body.String())
	}

	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/store/purchase", map[string]string{
		"item_id": avatarItem.ID.String(),
	}, token)
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 for purchase, got %d (%s)", rec.Code, rec.Body.String())
	}
	var purchaseData struct {
		InventoryID       uuid.UUID `json:"inventory_id"`
		ItemID            uuid.UUID `json:"item_id"`
		RemainingTobycoin int       `json:"remaining_tobycoin"`
	}
	_ = json.Unmarshal(env.Data, &purchaseData)
	if purchaseData.ItemID != avatarItem.ID || purchaseData.RemainingTobycoin != 20 {
		t.Fatalf("unexpected purchase response: %+v", purchaseData)
	}

	// 5. Duplicate purchase -> 409 ITEM_ALREADY_OWNED
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/store/purchase", map[string]string{
		"item_id": avatarItem.ID.String(),
	}, token)
	if rec.Code != http.StatusConflict || env.Error == nil || env.Error.Code != "ITEM_ALREADY_OWNED" {
		t.Fatalf("expected 409 ITEM_ALREADY_OWNED, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 6. Check inventory & equip avatar -> reflected in GET /users/me
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me/inventory", nil, token)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for /users/me/inventory, got %d (%s)", rec.Code, rec.Body.String())
	}
	var invList struct {
		Items []struct {
			ItemID    uuid.UUID `json:"item_id"`
			IsEquiped bool      `json:"is_equiped"`
		} `json:"items"`
	}
	_ = json.Unmarshal(env.Data, &invList)
	if len(invList.Items) != 1 || invList.Items[0].ItemID != avatarItem.ID || invList.Items[0].IsEquiped {
		t.Fatalf("unexpected inventory list before equip: %+v", invList.Items)
	}

	rec, env = doJSONRequest(t, router, http.MethodPatch, "/api/v1/users/me/inventory/"+avatarItem.ID.String()+"/equip", nil, token)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for equip, got %d (%s)", rec.Code, rec.Body.String())
	}
	var equipData struct {
		IsEquiped  bool   `json:"is_equiped"`
		AvatarPath string `json:"avatar_path"`
	}
	_ = json.Unmarshal(env.Data, &equipData)
	if !equipData.IsEquiped || equipData.AvatarPath != avatarAsset {
		t.Fatalf("unexpected equip response: %+v", equipData)
	}

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me", nil, token)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 for /users/me, got %d (%s)", rec.Code, rec.Body.String())
	}
	var meData struct {
		Tobycoin   int    `json:"tobycoin"`
		AvatarPath string `json:"avatar_path"`
	}
	_ = json.Unmarshal(env.Data, &meData)
	if meData.Tobycoin != 20 || meData.AvatarPath != avatarAsset {
		t.Fatalf("expected tobycoin=20 and avatar_path=%q in /users/me, got %+v", avatarAsset, meData)
	}
}

func TestHTTPIntegration_ReviewsReportsAndAdmin(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping HTTP integration test")
	}

	db, err := database.NewConnection(dsn, "test", database.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}

	jwtMgr, err := security.NewJWTManager("integration-test-secret", 24)
	if err != nil {
		t.Fatalf("failed creating jwt manager: %v", err)
	}
	router := httpserver.NewRouter(db, jwtMgr, "test")

	ctx := context.Background()
	playerRepo := usersInfra.NewPostgresPlayerRepository(db)
	gameRepo := gamesInfra.NewPostgresGameRepository(db)
	suffix := uuid.New().String()[:8]

	// Seed game
	gameSlug := "etapa6-" + suffix
	game, err := gamesDomain.NewGame("Etapa6 Game "+suffix, gameSlug, "Juego de prueba etapa 6", "etapa6_thumb.png")
	if err != nil {
		t.Fatalf("failed creating game entity: %v", err)
	}
	if err := gameRepo.Create(ctx, game); err != nil {
		t.Fatalf("failed seeding game: %v", err)
	}

	// Seed admin player directly + generate admin token
	adminHash, _ := security.HashPassword("admin123")
	adminPlayer, err := usersDomain.NewPlayer("admin_"+suffix+"@example.com", adminHash, "Admin_"+suffix)
	if err != nil {
		t.Fatalf("failed creating admin entity: %v", err)
	}
	adminPlayer.Role = usersDomain.RoleAdmin
	if err := playerRepo.Create(ctx, adminPlayer); err != nil {
		t.Fatalf("failed seeding admin player: %v", err)
	}
	adminToken, err := jwtMgr.GeneratePlayerToken(adminPlayer.ID.String(), string(usersDomain.RoleAdmin))
	if err != nil {
		t.Fatalf("failed generating admin token: %v", err)
	}

	// Register Player A and Player B
	rec, env := doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":    "rev_a_" + suffix + "@example.com",
		"password": "password123",
		"nickname": "RevA_" + suffix,
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for player A register, got %d (%s)", rec.Code, rec.Body.String())
	}
	var regA struct {
		Token  string `json:"token"`
		Player struct {
			PlayerID string `json:"player_id"`
		} `json:"player"`
	}
	_ = json.Unmarshal(env.Data, &regA)

	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":    "rev_b_" + suffix + "@example.com",
		"password": "password123",
		"nickname": "RevB_" + suffix,
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for player B register, got %d (%s)", rec.Code, rec.Body.String())
	}
	var regB struct {
		Token  string `json:"token"`
		Player struct {
			PlayerID string `json:"player_id"`
		} `json:"player"`
	}
	_ = json.Unmarshal(env.Data, &regB)

	// 1. Player A creates a review; Player B cannot edit it (403)
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/games/"+gameSlug+"/reviews", map[string]any{
		"rating":  5,
		"comment": "Excelente juego",
	}, regA.Token)
	if rec.Code != http.StatusCreated || !env.Success {
		t.Fatalf("expected 201 creating review, got %d (%s)", rec.Code, rec.Body.String())
	}
	var createdReview struct {
		ReviewID string `json:"review_id"`
	}
	_ = json.Unmarshal(env.Data, &createdReview)

	rec, _ = doJSONRequest(t, router, http.MethodPatch, "/api/v1/reviews/"+createdReview.ReviewID, map[string]any{
		"rating": 1,
	}, regB.Token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 editing another user's review, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Public GET reviews includes display_name and average_rating
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/games/"+gameSlug+"/reviews", nil, "")
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 listing reviews, got %d (%s)", rec.Code, rec.Body.String())
	}
	var listReviews struct {
		AverageRating float64 `json:"average_rating"`
		Reviews       []struct {
			DisplayName string `json:"display_name"`
		} `json:"reviews"`
	}
	_ = json.Unmarshal(env.Data, &listReviews)
	if listReviews.AverageRating != 5 || len(listReviews.Reviews) != 1 || listReviews.Reviews[0].DisplayName != "RevA_"+suffix {
		t.Fatalf("unexpected review list payload: %+v", listReviews)
	}

	// 3. Admin listing endpoints are role-protected, filtered, and paginated
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/players?search=RevA_"+suffix+"&limit=1&offset=0", nil, adminToken)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 listing players as admin, got %d (%s)", rec.Code, rec.Body.String())
	}
	var adminPlayers struct {
		Players []struct {
			PlayerID string `json:"player_id"`
			Nickname string `json:"nickname"`
			Display  string `json:"display_name"`
			Role     string `json:"role"`
			Email    string `json:"email"`
		} `json:"players"`
		TotalCount int64 `json:"total_count"`
		Limit      int   `json:"limit"`
		Offset     int   `json:"offset"`
	}
	if err := json.Unmarshal(env.Data, &adminPlayers); err != nil {
		t.Fatalf("failed decoding admin player list: %v", err)
	}
	if len(adminPlayers.Players) != 1 || adminPlayers.TotalCount != 1 ||
		adminPlayers.Players[0].Nickname != "reva_"+suffix ||
		adminPlayers.Players[0].Role != "player" ||
		adminPlayers.Players[0].Email != "" ||
		adminPlayers.Limit != 1 || adminPlayers.Offset != 0 {
		t.Fatalf("unexpected admin player list payload: %+v", adminPlayers)
	}
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/players?limit=101", nil, adminToken)
	if rec.Code != http.StatusBadRequest || env.Error == nil || env.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("expected 400 for invalid player page size, got %d (%s)", rec.Code, rec.Body.String())
	}
	rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/players", nil, regA.Token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 listing players as player, got %d (%s)", rec.Code, rec.Body.String())
	}

	reviewListPath := fmt.Sprintf("/api/v1/admin/reviews?game_id=%d&limit=1&offset=0", game.ID)
	rec, env = doJSONRequest(t, router, http.MethodGet, reviewListPath, nil, adminToken)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 listing reviews for moderation, got %d (%s)", rec.Code, rec.Body.String())
	}
	var adminReviews struct {
		Reviews []struct {
			ReviewID string `json:"review_id"`
			GameName string `json:"game_name"`
			GameSlug string `json:"game_slug"`
			Display  string `json:"display_name"`
			Rating   int    `json:"rating"`
		} `json:"reviews"`
		TotalCount int64 `json:"total_count"`
		Limit      int   `json:"limit"`
		Offset     int   `json:"offset"`
	}
	if err := json.Unmarshal(env.Data, &adminReviews); err != nil {
		t.Fatalf("failed decoding moderation review list: %v", err)
	}
	if len(adminReviews.Reviews) != 1 || adminReviews.TotalCount != 1 ||
		adminReviews.Reviews[0].ReviewID != createdReview.ReviewID ||
		adminReviews.Reviews[0].GameName != game.Name ||
		adminReviews.Reviews[0].GameSlug != gameSlug ||
		adminReviews.Reviews[0].Display != "RevA_"+suffix ||
		adminReviews.Reviews[0].Rating != 5 ||
		adminReviews.Limit != 1 || adminReviews.Offset != 0 {
		t.Fatalf("unexpected moderation review list payload: %+v", adminReviews)
	}
	rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/reviews", nil, regA.Token)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 listing reviews as player, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. Player A creates a report and lists own reports
	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/reports", map[string]any{
		"game_slug":   gameSlug,
		"description": "Error visual en pantalla",
	}, regA.Token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating report, got %d (%s)", rec.Code, rec.Body.String())
	}
	var createdReport struct {
		ReportID string `json:"report_id"`
	}
	_ = json.Unmarshal(env.Data, &createdReport)

	rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/users/me/reports", nil, regA.Token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 listing own reports, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 4. Player A cannot call AdminOnly endpoint (exact 403 message)
	rec, env = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/players/"+regB.Player.PlayerID+"/role", map[string]any{
		"role": "moderator",
	}, regA.Token)
	if rec.Code != http.StatusForbidden || env.Error == nil || env.Error.Message != "Acceso denegado. No tiene permisos de administrador." {
		t.Fatalf("expected exact 403 admin message, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 5. Admin promotes Player B to moderator; old Player B token is revoked (401), new login succeeds
	rec, _ = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/players/"+regB.Player.PlayerID+"/role", map[string]any{
		"role": "moderator",
	}, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 promoting player B, got %d (%s)", rec.Code, rec.Body.String())
	}

	rec, _ = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/reports/"+createdReport.ReportID+"/status", map[string]any{
		"status": "resolved",
	}, regB.Token)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for stale pre-promotion token, got %d (%s)", rec.Code, rec.Body.String())
	}

	rec, env = doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email":    "rev_b_" + suffix + "@example.com",
		"password": "password123",
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 logging in promoted moderator, got %d (%s)", rec.Code, rec.Body.String())
	}
	var modLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &modLogin)
	modToken := modLogin.Token

	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/reviews", nil, modToken)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 listing reviews as moderator, got %d (%s)", rec.Code, rec.Body.String())
	}
	rec, _ = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/players", nil, modToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 listing players as moderator, got %d (%s)", rec.Code, rec.Body.String())
	}
	rec, env = doJSONRequest(t, router, http.MethodGet, "/api/v1/admin/players?search=RevB_"+suffix+"&role=moderator", nil, adminToken)
	if rec.Code != http.StatusOK || !env.Success {
		t.Fatalf("expected 200 filtering moderators as admin, got %d (%s)", rec.Code, rec.Body.String())
	}
	var promotedPlayerList struct {
		Players []struct {
			Nickname string `json:"nickname"`
			Role     string `json:"role"`
		} `json:"players"`
		TotalCount int64 `json:"total_count"`
	}
	if err := json.Unmarshal(env.Data, &promotedPlayerList); err != nil {
		t.Fatalf("failed decoding filtered moderator list: %v", err)
	}
	if len(promotedPlayerList.Players) != 1 || promotedPlayerList.TotalCount != 1 ||
		promotedPlayerList.Players[0].Nickname != "revb_"+suffix ||
		promotedPlayerList.Players[0].Role != "moderator" {
		t.Fatalf("unexpected filtered moderator list: %+v", promotedPlayerList)
	}

	rec, _ = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/reports/"+createdReport.ReportID+"/status", map[string]any{
		"status": "resolved",
	}, modToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating report status as moderator, got %d (%s)", rec.Code, rec.Body.String())
	}

	rec, _ = doJSONRequest(t, router, http.MethodDelete, "/api/v1/admin/reviews/"+createdReview.ReviewID, nil, modToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting review as moderator, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 6. Admin creates and disables a game
	newSlug := "admin-game-" + suffix
	rec, _ = doJSONRequest(t, router, http.MethodPost, "/api/v1/admin/games", map[string]any{
		"name":           "Admin Game " + suffix,
		"name_slug":      newSlug,
		"description":    "Creado por admin",
		"thumbnail_slug": "admin_thumb.png",
	}, adminToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating game as admin, got %d (%s)", rec.Code, rec.Body.String())
	}

	isActiveFalse := false
	rec, _ = doJSONRequest(t, router, http.MethodPatch, "/api/v1/admin/games/"+newSlug, map[string]any{
		"is_active": isActiveFalse,
	}, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating game as admin, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestHTTPIntegration_AvatarUpload(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping HTTP integration test")
	}

	db, err := database.NewConnection(dsn, "test", database.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("failed to connect to test DB: %v", err)
	}

	jwtMgr, err := security.NewJWTManager("integration-test-secret", 24)
	if err != nil {
		t.Fatalf("failed creating jwt manager: %v", err)
	}

	uploadDir := t.TempDir()
	store, err := localstorage.New(uploadDir, "/uploads")
	if err != nil {
		t.Fatalf("failed creating local storage: %v", err)
	}
	router := httpserver.NewRouterWithStorage(db, jwtMgr, "test", store, uploadDir)

	suffix := uuid.New().String()[:8]
	rec, env := doJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":    "avatar_" + suffix + "@example.com",
		"password": "password123",
		"nickname": "Av_" + suffix,
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for register, got %d (%s)", rec.Code, rec.Body.String())
	}
	var reg struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(env.Data, &reg)

	// 1. Valid PNG upload
	pngPayload := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E,
		0x44, 0xAE, 0x42, 0x60, 0x82,
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "avatar.png")
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}
	_, _ = part.Write(pngPayload)
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/avatar", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+reg.Token)
	uploadRec := httptest.NewRecorder()
	router.ServeHTTP(uploadRec, req)

	if uploadRec.Code != http.StatusOK {
		t.Fatalf("expected 200 uploading avatar, got %d (%s)", uploadRec.Code, uploadRec.Body.String())
	}
	var uploadEnv apiEnvelope
	_ = json.Unmarshal(uploadRec.Body.Bytes(), &uploadEnv)
	var playerOut struct {
		AvatarPath string `json:"avatar_path"`
	}
	_ = json.Unmarshal(uploadEnv.Data, &playerOut)
	if !strings.HasPrefix(playerOut.AvatarPath, "/uploads/avatars/") {
		t.Fatalf("unexpected avatar_path: %q", playerOut.AvatarPath)
	}

	// Verify static serving of uploaded file and blocking of .meta / directory listing
	staticReq := httptest.NewRequest(http.MethodGet, playerOut.AvatarPath, nil)
	staticRec := httptest.NewRecorder()
	router.ServeHTTP(staticRec, staticReq)
	if staticRec.Code != http.StatusOK || !bytes.Equal(staticRec.Body.Bytes(), pngPayload) {
		t.Fatalf("expected 200 and matching PNG bytes at %s, got %d", playerOut.AvatarPath, staticRec.Code)
	}
	if staticRec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("expected X-Content-Type-Options=nosniff, got %q", staticRec.Header().Get("X-Content-Type-Options"))
	}

	metaReq := httptest.NewRequest(http.MethodGet, strings.Replace(playerOut.AvatarPath, "/uploads/", "/uploads/.meta/", 1)+".json", nil)
	metaRec := httptest.NewRecorder()
	router.ServeHTTP(metaRec, metaReq)
	if metaRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for .meta access, got %d", metaRec.Code)
	}

	dirReq := httptest.NewRequest(http.MethodGet, "/uploads/avatars/", nil)
	dirRec := httptest.NewRecorder()
	router.ServeHTTP(dirRec, dirReq)
	if dirRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for directory listing, got %d", dirRec.Code)
	}

	// 2. Reject unsupported MIME type (text/plain)
	var badBody bytes.Buffer
	badWriter := multipart.NewWriter(&badBody)
	badPart, _ := badWriter.CreateFormFile("file", "note.txt")
	_, _ = badPart.Write([]byte("not an image"))
	_ = badWriter.Close()

	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/avatar", &badBody)
	badReq.Header.Set("Content-Type", badWriter.FormDataContentType())
	badReq.Header.Set("Authorization", "Bearer "+reg.Token)
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-image file, got %d (%s)", badRec.Code, badRec.Body.String())
	}
}
