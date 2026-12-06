package security

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("example")
	if err != nil {
		t.Fatalf("unexpected hashing error: %v", err)
	}
	if err := CheckPassword(hash, "example"); err != nil {
		t.Errorf("expected valid password match, got %v", err)
	}
	if err := CheckPassword(hash, "wrong"); err == nil {
		t.Error("expected error for mismatched password")
	}
}

func TestJWTManager_PlayerToken(t *testing.T) {
	mgr, err := NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("unexpected error creating JWTManager: %v", err)
	}

	playerToken, err := mgr.GeneratePlayerToken("player-uuid-1", "player")
	if err != nil {
		t.Fatalf("unexpected error generating player token: %v", err)
	}

	claims, err := mgr.VerifyToken(playerToken)
	if err != nil {
		t.Fatalf("failed verifying player token: %v", err)
	}
	if claims.Subject != "player-uuid-1" || claims.Role != "player" || claims.IsGuest {
		t.Errorf("unexpected player claims: %+v", claims)
	}
}

func TestJWTManager_GuestToken(t *testing.T) {
	mgr, err := NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("unexpected error creating JWTManager: %v", err)
	}

	guestToken, err := mgr.GenerateGuestToken("guest-uuid-1", "invitado_1234", "Invitado_1234")
	if err != nil {
		t.Fatalf("unexpected error generating guest token: %v", err)
	}

	guestClaims, err := mgr.VerifyToken(guestToken)
	if err != nil {
		t.Fatalf("failed verifying guest token: %v", err)
	}
	if !guestClaims.IsGuest || guestClaims.Role != "guest" || guestClaims.Nickname != "invitado_1234" || guestClaims.DisplayName != "Invitado_1234" {
		t.Errorf("unexpected guest claims: %+v", guestClaims)
	}
}

func TestJWTManager_MatchTokenSeparation(t *testing.T) {
	mgr, err := NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("unexpected error creating JWTManager: %v", err)
	}

	matchToken, claims, err := mgr.GenerateMatchToken("player-uuid-1", "trivia", "standard", "sess-123", 10*time.Minute)
	if err != nil {
		t.Fatalf("GenerateMatchToken() error = %v", err)
	}
	if claims.SessionID != "sess-123" || claims.GameSlug != "trivia" {
		t.Fatalf("unexpected match claims: %+v", claims)
	}

	verified, err := mgr.VerifyMatchToken(matchToken)
	if err != nil {
		t.Fatalf("VerifyMatchToken() error = %v", err)
	}
	if verified.Subject != "player-uuid-1" || verified.SessionID != "sess-123" {
		t.Errorf("unexpected verified match claims: %+v", verified)
	}

	if _, err := mgr.VerifyToken(matchToken); err == nil {
		t.Error("VerifyToken() should reject a match token")
	}
}

func TestJWTManager_VerifyToken_RejectsInvalidClaimsAndMissingExp(t *testing.T) {
	mgr, err := NewJWTManager("test", 24)
	if err != nil {
		t.Fatalf("unexpected error creating JWTManager: %v", err)
	}

	signCustom := func(claims TokenClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		s, err := tok.SignedString([]byte("test"))
		if err != nil {
			t.Fatalf("failed signing custom token: %v", err)
		}
		return s
	}

	future := jwt.NewNumericDate(time.Now().UTC().Add(time.Hour))
	past := jwt.NewNumericDate(time.Now().UTC().Add(-time.Hour))

	cases := []struct {
		name  string
		token string
	}{
		{
			name: "missing exp",
			token: signCustom(TokenClaims{
				Role:             "player",
				RegisteredClaims: jwt.RegisteredClaims{Subject: "player-uuid-1"},
			}),
		},
		{
			name: "expired",
			token: signCustom(TokenClaims{
				Role:             "player",
				RegisteredClaims: jwt.RegisteredClaims{Subject: "player-uuid-1", ExpiresAt: past},
			}),
		},
		{
			name: "missing subject",
			token: signCustom(TokenClaims{
				Role:             "player",
				RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: future},
			}),
		},
		{
			name: "missing role",
			token: signCustom(TokenClaims{
				RegisteredClaims: jwt.RegisteredClaims{Subject: "player-uuid-1", ExpiresAt: future},
			}),
		},
		{
			name: "inconsistent guest flag true with player role",
			token: signCustom(TokenClaims{
				Role:             "player",
				IsGuest:          true,
				RegisteredClaims: jwt.RegisteredClaims{Subject: "player-uuid-1", ExpiresAt: future},
			}),
		},
		{
			name: "inconsistent guest flag false with guest role",
			token: signCustom(TokenClaims{
				Role:             "guest",
				IsGuest:          false,
				RegisteredClaims: jwt.RegisteredClaims{Subject: "guest-uuid-1", ExpiresAt: future},
			}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := mgr.VerifyToken(tc.token); err == nil {
				t.Errorf("VerifyToken(%s) expected error, got nil", tc.name)
			}
		})
	}
}
