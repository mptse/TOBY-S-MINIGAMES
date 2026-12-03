package application

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	scoresDomain "github.com/toby-minigames/server/internal/modules/scores/domain"
	"github.com/toby-minigames/server/internal/shared/security"
)

type stubScoreGameRepo struct {
	game *gamesDomain.Game
}

func (r *stubScoreGameRepo) Create(_ context.Context, _ *gamesDomain.Game) error { return nil }
func (r *stubScoreGameRepo) Update(_ context.Context, _ *gamesDomain.Game) error { return nil }
func (r *stubScoreGameRepo) FindByID(_ context.Context, _ int) (*gamesDomain.Game, error) {
	return r.game, nil
}
func (r *stubScoreGameRepo) FindBySlug(_ context.Context, slug string) (*gamesDomain.Game, error) {
	if r.game != nil && r.game.Slug == slug {
		return r.game, nil
	}
	return nil, gamesDomain.ErrGameNotFound
}
func (r *stubScoreGameRepo) ListActive(_ context.Context) ([]*gamesDomain.Game, error) {
	return nil, nil
}
func (r *stubScoreGameRepo) ListActiveByCategory(_ context.Context, _ string) ([]*gamesDomain.Game, error) {
	return nil, nil
}

type stubMatchRepo struct {
	seen map[string]*scoresDomain.RecordedMatchResult
}

func (r *stubMatchRepo) Create(_ context.Context, _ *scoresDomain.MatchHistory) error { return nil }
func (r *stubMatchRepo) ListByPlayer(_ context.Context, _ uuid.UUID, _ scoresDomain.MatchFilter) ([]*scoresDomain.MatchHistory, error) {
	return nil, nil
}
func (r *stubMatchRepo) RecordMatchTransaction(_ context.Context, match *scoresDomain.MatchHistory, _ map[string]any) (*scoresDomain.RecordedMatchResult, error) {
	if r.seen == nil {
		r.seen = make(map[string]*scoresDomain.RecordedMatchResult)
	}
	if match.ClientMatchID != nil {
		if prev, ok := r.seen[*match.ClientMatchID]; ok {
			replay := *prev
			replay.IdempotentReplay = true
			return &replay, nil
		}
	}
	res := &scoresDomain.RecordedMatchResult{
		MatchID:         match.ID,
		ScoreObtained:   match.ScoreObtained,
		XPEarned:        match.XPEarned,
		TobycoinsEarned: match.TobycoinsEarned,
		TotalExp:        match.XPEarned,
		TotalTobycoin:   match.TobycoinsEarned,
		HighestScore:    match.ScoreObtained,
		MatchesPlayed:   1,
	}
	if match.ClientMatchID != nil {
		r.seen[*match.ClientMatchID] = res
	}
	return res, nil
}

func TestCalculateRewards(t *testing.T) {
	cases := []struct {
		name      string
		score     int
		wantXP    int
		wantCoins int
	}{
		{name: "zero score", score: 0, wantXP: 0, wantCoins: 0},
		{name: "negative score", score: -10, wantXP: 0, wantCoins: 0},
		{name: "low positive score gets minimums", score: 15, wantXP: 5, wantCoins: 1},
		{name: "mid score", score: 1000, wantXP: 100, wantCoins: 20},
		{name: "high score hits caps", score: 50000, wantXP: 500, wantCoins: 100},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			xp, coins := CalculateRewards(tc.score)
			if xp != tc.wantXP || coins != tc.wantCoins {
				t.Errorf("CalculateRewards(%d) = (%d, %d), want (%d, %d)", tc.score, xp, coins, tc.wantXP, tc.wantCoins)
			}
		})
	}
}

func TestScoreService_SecurityAndIdempotency(t *testing.T) {
	ctx := context.Background()
	game, _ := gamesDomain.NewGame("Trivia", "trivia", "Desc", "thumb.png")
	game.ID = 1
	jwtMgr, _ := security.NewJWTManager("score-test-secret", 24)
	svc := NewScoreService(&stubMatchRepo{}, &stubScoreGameRepo{game: game}).WithMatchSessionSecurity(jwtMgr, true)

	playerID := uuid.New()

	// Missing required match_token when requireMatchToken=true
	if _, err := svc.RecordScoreWithInput(ctx, RecordScoreInput{
		PlayerID:  playerID,
		SubjectID: playerID.String(),
		GameSlug:  "trivia",
		Score:     100,
	}); err == nil {
		t.Error("expected validation error when match_token is missing")
	}

	// Score exceeding MaxScorePerMatch
	if _, err := svc.RecordScoreWithInput(ctx, RecordScoreInput{
		PlayerID:  playerID,
		SubjectID: playerID.String(),
		GameSlug:  "trivia",
		Score:     MaxScorePerMatch + 1,
	}); err == nil {
		t.Error("expected validation error when score exceeds MaxScorePerMatch")
	}

	// Oversized game_data (>16KB)
	if _, err := svc.RecordScoreWithInput(ctx, RecordScoreInput{
		PlayerID:  playerID,
		SubjectID: playerID.String(),
		GameSlug:  "trivia",
		Score:     100,
		GameData:  map[string]any{"blob": strings.Repeat("a", MaxGameDataBytes+10)},
	}); err == nil {
		t.Error("expected validation error for oversized game_data")
	}

	// Valid match token minted 5 seconds ago -> accepted once, idempotent replay on second submit
	sessionID := uuid.NewString()
	oldToken, _, err := jwtMgr.GenerateMatchToken(playerID.String(), "trivia", "standard", sessionID, 10*time.Minute)
	if err != nil {
		t.Fatalf("GenerateMatchToken() error = %v", err)
	}
	// Note: minted <1s ago fails minMatchElapsed for positive score; score=0 is allowed immediately
	out1, err := svc.RecordScoreWithInput(ctx, RecordScoreInput{
		PlayerID:   playerID,
		SubjectID:  playerID.String(),
		GameSlug:   "trivia",
		Score:      0,
		MatchToken: oldToken,
	})
	if err != nil {
		t.Fatalf("RecordScoreWithInput() unexpected error: %v", err)
	}
	if out1.IdempotentReplay {
		t.Error("first submission should not be marked as IdempotentReplay")
	}

	out2, err := svc.RecordScoreWithInput(ctx, RecordScoreInput{
		PlayerID:   playerID,
		SubjectID:  playerID.String(),
		GameSlug:   "trivia",
		Score:      0,
		MatchToken: oldToken,
	})
	if err != nil {
		t.Fatalf("second RecordScoreWithInput() unexpected error: %v", err)
	}
	if !out2.IdempotentReplay || *out2.MatchID != *out1.MatchID {
		t.Errorf("expected idempotent replay with same match_id, got %+v", out2)
	}
}
