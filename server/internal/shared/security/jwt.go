package security

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenClaims define los claims personalizados incluidos en los tokens JWT.
type TokenClaims struct {
	TokenType    string `json:"typ,omitempty"`
	Role         string `json:"role"`
	IsGuest      bool   `json:"is_guest"`
	TokenVersion int    `json:"tv,omitempty"`
	Nickname     string `json:"nickname,omitempty"`
	DisplayName  string `json:"display_name,omitempty"`
	jwt.RegisteredClaims
}

// MatchTokenClaims define los claims firmados para una sesion de partida individual.
type MatchTokenClaims struct {
	TokenType string `json:"typ"`
	SessionID string `json:"sid"`
	GameSlug  string `json:"game_slug"`
	GameMode  string `json:"game_mode"`
	jwt.RegisteredClaims
}

// JWTManager administra la emision y validacion de tokens JWT firmados con HS256.
type JWTManager struct {
	secret     []byte
	expiration time.Duration
}

// NewJWTManager crea una nueva instancia de JWTManager.
func NewJWTManager(secret string, expirationHours int) (*JWTManager, error) {
	if secret == "" {
		return nil, errors.New("jwt secret cannot be empty")
	}
	if expirationHours <= 0 {
		expirationHours = 24
	}
	return &JWTManager{
		secret:     []byte(secret),
		expiration: time.Duration(expirationHours) * time.Hour,
	}, nil
}

// GeneratePlayerToken emite un JWT para un jugador registrado con version de sesion inicial 1.
func (m *JWTManager) GeneratePlayerToken(playerID, role string) (string, error) {
	return m.GeneratePlayerTokenWithVersion(playerID, role, 1)
}

// GeneratePlayerTokenWithVersion emite un JWT para un jugador registrado incluyendo su token_version vigente.
func (m *JWTManager) GeneratePlayerTokenWithVersion(playerID, role string, tokenVersion int) (string, error) {
	if tokenVersion < 1 {
		tokenVersion = 1
	}
	return m.generate(playerID, role, false, tokenVersion, "", "")
}

// GenerateGuestToken emite un JWT temporal para un jugador invitado sin persistencia en BD.
func (m *JWTManager) GenerateGuestToken(guestID, nickname, displayName string) (string, error) {
	return m.generate(guestID, "guest", true, 0, nickname, displayName)
}

func (m *JWTManager) generate(subject, role string, isGuest bool, tokenVersion int, nickname, displayName string) (string, error) {
	if strings.TrimSpace(subject) == "" {
		return "", errors.New("jwt subject cannot be empty")
	}
	if strings.TrimSpace(role) == "" {
		return "", errors.New("jwt role cannot be empty")
	}
	if isGuest != (role == "guest") {
		return "", errors.New("jwt guest flag does not match role")
	}
	now := time.Now().UTC()
	claims := TokenClaims{
		TokenType:    "access",
		Role:         role,
		IsGuest:      isGuest,
		TokenVersion: tokenVersion,
		Nickname:     nickname,
		DisplayName:  displayName,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.expiration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT token: %w", err)
	}
	return signed, nil
}

// VerifyToken valida la firma, expiracion obligatoria y claims requeridos de un JWT de acceso.
func (m *JWTManager) VerifyToken(tokenStr string) (*TokenClaims, error) {
	if strings.TrimSpace(tokenStr) == "" {
		return nil, errors.New("token cannot be empty")
	}

	token, err := jwt.ParseWithClaims(
		tokenStr,
		&TokenClaims{},
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return m.secret, nil
		},
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired token: %w", err)
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid || claims.TokenType == "match" {
		return nil, errors.New("invalid token claims")
	}
	if strings.TrimSpace(claims.Subject) == "" {
		return nil, errors.New("invalid token claims: missing subject")
	}
	if strings.TrimSpace(claims.Role) == "" {
		return nil, errors.New("invalid token claims: missing role")
	}
	if claims.IsGuest != (claims.Role == "guest") {
		return nil, errors.New("invalid token claims: inconsistent guest role")
	}

	return claims, nil
}

// GenerateMatchToken emite un token firmado de corta duracion para autenticar una sesion de partida.
func (m *JWTManager) GenerateMatchToken(subject, gameSlug, gameMode, sessionID string, ttl time.Duration) (string, *MatchTokenClaims, error) {
	if ttl <= 0 {
		ttl = 2 * time.Hour
	}
	now := time.Now().UTC()
	claims := &MatchTokenClaims{
		TokenType: "match",
		SessionID: sessionID,
		GameSlug:  gameSlug,
		GameMode:  gameMode,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", nil, fmt.Errorf("failed to sign match token: %w", err)
	}
	return signed, claims, nil
}

// VerifyMatchToken valida un token firmado de sesion de partida.
func (m *JWTManager) VerifyMatchToken(tokenStr string) (*MatchTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &MatchTokenClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid or expired match token: %w", err)
	}

	claims, ok := token.Claims.(*MatchTokenClaims)
	if !ok || !token.Valid || claims.TokenType != "match" || claims.SessionID == "" {
		return nil, errors.New("invalid match token claims")
	}
	return claims, nil
}
