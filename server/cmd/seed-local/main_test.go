package main

import (
	"strings"
	"testing"

	"github.com/toby-minigames/server/internal/modules/users/domain"
)

func TestLocalAccountsCoverEachInteractiveRole(t *testing.T) {
	roles := make(map[domain.PlayerRole]bool)
	emails := make(map[string]bool)
	for _, account := range localAccounts {
		if roles[account.role] {
			t.Fatalf("duplicate seeded role %q", account.role)
		}
		if emails[account.email] {
			t.Fatalf("duplicate seeded email %q", account.email)
		}
		roles[account.role] = true
		emails[account.email] = true
	}

	for _, role := range []domain.PlayerRole{domain.RolePlayer, domain.RoleModerator, domain.RoleAdmin} {
		if !roles[role] {
			t.Errorf("missing local seed account for role %q", role)
		}
	}
}

func TestGeneratePasswordProducesValidLoginPassword(t *testing.T) {
	first, err := generatePassword()
	if err != nil {
		t.Fatalf("generatePassword() error = %v", err)
	}
	second, err := generatePassword()
	if err != nil {
		t.Fatalf("generatePassword() second call error = %v", err)
	}
	if len(first) < 6 || len(first) > 72 {
		t.Fatalf("generated password length = %d, want 6..72", len(first))
	}
	if strings.Contains(first, "=") {
		t.Fatal("generated password must not include base64 padding")
	}
	if first == second {
		t.Fatal("generated passwords should be independent")
	}
}
