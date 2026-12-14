package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/toby-minigames/server/internal/infrastructure/config"
	usersDomain "github.com/toby-minigames/server/internal/modules/users/domain"
	usersInfra "github.com/toby-minigames/server/internal/modules/users/infrastructure"
	"github.com/toby-minigames/server/internal/shared/database"
	"github.com/toby-minigames/server/internal/shared/security"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type seedAccount struct {
	email       string
	displayName string
	role        usersDomain.PlayerRole
}

type seedResult struct {
	seedAccount
	password    string
	created     bool
	reset       bool
	roleUpdated bool
}

var localAccounts = []seedAccount{
	{
		email:       "local-seed-player@toby.test",
		displayName: "Local Seed Player",
		role:        usersDomain.RolePlayer,
	},
	{
		email:       "local-seed-moderator@toby.test",
		displayName: "Local Seed Moderator",
		role:        usersDomain.RoleModerator,
	},
	{
		email:       "local-seed-admin@toby.test",
		displayName: "Local Seed Admin",
		role:        usersDomain.RoleAdmin,
	},
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	resetPasswords := flag.Bool("reset-passwords", false, "replace passwords for the local seed accounts")
	flag.Parse()

	cfg := config.Load()
	if strings.TrimSpace(os.Getenv("ENVIRONMENT")) != "development" {
		return errors.New("refusing to seed users: set ENVIRONMENT=development explicitly")
	}
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL must be configured")
	}

	db, err := database.NewConnection(cfg.DatabaseURL, cfg.Environment, database.DefaultPoolConfig())
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	db = db.Session(&gorm.Session{Logger: db.Logger.LogMode(logger.Silent)})
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := database.Ping(ctx, db); err != nil {
		return fmt.Errorf("database is not ready: %w", err)
	}

	results, err := seedDevelopmentAccounts(ctx, db, *resetPasswords)
	if err != nil {
		return err
	}

	fmt.Println("Local test accounts:")
	for _, result := range results {
		state := "already present; password unchanged"
		if result.created {
			state = "created"
		} else if result.reset {
			state = "password reset"
		} else if result.roleUpdated {
			state = "role ensured; password unchanged"
		}
		fmt.Printf("- %s (%s): %s\n", result.email, result.role, state)
		if result.password != "" {
			fmt.Printf("  Password: %s\n", result.password)
		}
	}
	return nil
}

func seedDevelopmentAccounts(ctx context.Context, db *gorm.DB, resetPasswords bool) ([]seedResult, error) {
	results := make([]seedResult, 0, len(localAccounts))
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := usersInfra.NewPostgresPlayerRepository(tx)
		for _, account := range localAccounts {
			player, err := repo.FindByEmail(ctx, account.email)
			if errors.Is(err, usersDomain.ErrPlayerNotFound) {
				password, err := generatePassword()
				if err != nil {
					return fmt.Errorf("generate password for %s: %w", account.email, err)
				}
				passwordHash, err := security.HashPassword(password)
				if err != nil {
					return fmt.Errorf("hash password for %s: %w", account.email, err)
				}
				player, err := usersDomain.NewPlayer(account.email, passwordHash, account.displayName)
				if err != nil {
					return fmt.Errorf("create seed player %s: %w", account.email, err)
				}
				player.Role = account.role
				if err := repo.Create(ctx, player); err != nil {
					return fmt.Errorf("persist seed player %s: %w", account.email, err)
				}
				results = append(results, seedResult{seedAccount: account, password: password, created: true})
				continue
			}
			if err != nil {
				return fmt.Errorf("find seed player %s: %w", account.email, err)
			}

			if resetPasswords {
				password, err := generatePassword()
				if err != nil {
					return fmt.Errorf("generate password for %s: %w", account.email, err)
				}
				passwordHash, err := security.HashPassword(password)
				if err != nil {
					return fmt.Errorf("hash password for %s: %w", account.email, err)
				}
				tokenVersion := player.TokenVersion
				if tokenVersion < 1 {
					tokenVersion = 1
				}
				tokenVersion++
				update := tx.Model(&usersInfra.PlayerModel{}).
					Where("player_id = ?", player.ID).
					Updates(map[string]any{
						"password":      passwordHash,
						"role":          string(account.role),
						"token_version": tokenVersion,
					})
				if update.Error != nil {
					return fmt.Errorf("reset seed account %s: %w", account.email, update.Error)
				}
				if update.RowsAffected != 1 {
					return fmt.Errorf("reset seed account %s: player disappeared during update", account.email)
				}
				results = append(results, seedResult{seedAccount: account, password: password, reset: true})
				continue
			}

			roleUpdated := false
			if player.Role != account.role {
				tokenVersion := player.TokenVersion
				if tokenVersion < 1 {
					tokenVersion = 1
				}
				tokenVersion++
				role := account.role
				if err := repo.UpdateFields(ctx, player.ID, usersDomain.PlayerPatch{
					Role:         &role,
					TokenVersion: &tokenVersion,
				}); err != nil {
					return fmt.Errorf("ensure role for seed account %s: %w", account.email, err)
				}
				roleUpdated = true
			}
			results = append(results, seedResult{seedAccount: account, roleUpdated: roleUpdated})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("seed local accounts: %w", err)
	}
	return results, nil
}

func generatePassword() (string, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}
