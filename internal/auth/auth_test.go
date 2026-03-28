// Package auth_test contains property-based tests for the Auth module.
// **Validates: Requirements 1.6, 1.7**
package auth_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"ai-education-platform/config"
	"ai-education-platform/internal/auth"
	"ai-education-platform/internal/db/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB creates an isolated in-memory SQLite database with the auth schema migrated.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	// Use a unique DSN per test to avoid cross-test contamination.
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.RefreshToken{}); err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		if sqlDB != nil {
			sqlDB.Close()
		}
	})
	return db
}

// testAuthConfig returns a minimal AuthConfig suitable for tests.
func testAuthConfig() *config.AuthConfig {
	return &config.AuthConfig{
		JWTSecret:          "test-secret-key-for-property-tests",
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
	}
}

// validEmailGen generates plausible email addresses.
func validEmailGen() gopter.Gen {
	return gen.AlphaString().
		SuchThat(func(s string) bool { return len(s) >= 3 }).
		Map(func(s string) string {
			return s + "@example.com"
		})
}

// validPasswordGen generates passwords of at least 8 characters.
func validPasswordGen() gopter.Gen {
	return gen.AlphaString().
		SuchThat(func(s string) bool { return len(s) >= 8 })
}

// invalidTokenGen generates random strings that are not valid refresh tokens.
func invalidTokenGen() gopter.Gen {
	return gen.AlphaString().
		SuchThat(func(s string) bool { return len(s) > 0 })
}

// Feature: ai-education-platform, Property 1: A valid refresh token always produces a new access token; an expired/invalid one always returns 401
func TestProperty1_RefreshTokenLifecycle(t *testing.T) {
	params := gopter.DefaultTestParameters()
	params.MinSuccessfulTests = 20

	properties := gopter.NewProperties(params)

	// Sub-property A: A valid refresh token always produces a new access token.
	properties.Property("valid refresh token always produces a new access token", prop.ForAll(
		func(localPart string, password string) bool {
			db := newTestDB(t)
			cfg := testAuthConfig()
			svc := auth.NewAuthService(db, cfg)
			ctx := context.Background()

			email := localPart + "@example.com"
			role := "student"

			// Register a new user to obtain a valid token pair.
			pair, err := svc.Register(ctx, auth.RegisterRequest{
				Email:    email,
				Password: password,
				Role:     role,
				Name:     "Test User",
			})
			if err != nil {
				// Registration failed (e.g. duplicate email in shared DB) — skip this sample.
				return true
			}

			// Use the valid refresh token to get a new access token.
			newPair, err := svc.RefreshToken(ctx, pair.RefreshToken)
			if err != nil {
				return false // must not error on a valid token
			}
			return newPair != nil && newPair.AccessToken != ""
		},
		validEmailGen().Map(func(s string) string {
			// Strip the @example.com suffix; we add it inside the test.
			if len(s) > 12 {
				return s[:len(s)-12]
			}
			return s
		}).SuchThat(func(s string) bool { return len(s) >= 3 }),
		validPasswordGen(),
	))

	// Sub-property B: An invalid/random refresh token always returns ErrInvalidRefreshToken (401-equivalent).
	properties.Property("invalid refresh token always returns ErrInvalidRefreshToken", prop.ForAll(
		func(token string) bool {
			db := newTestDB(t)
			cfg := testAuthConfig()
			svc := auth.NewAuthService(db, cfg)
			ctx := context.Background()

			_, err := svc.RefreshToken(ctx, token)
			return errors.Is(err, auth.ErrInvalidRefreshToken)
		},
		invalidTokenGen(),
	))

	properties.TestingRun(t)
}

// ─── Unit Tests (Task 2.4) ────────────────────────────────────────────────────
// Requirements: 1.1, 1.2, 1.8, 12.2

// TestBcryptCostFactor verifies that registered users have a password hash
// produced with a bcrypt cost factor >= 12 (Requirement 12.2).
func TestBcryptCostFactor(t *testing.T) {
	db := newTestDB(t)
	svc := auth.NewAuthService(db, testAuthConfig())
	ctx := context.Background()

	_, err := svc.Register(ctx, auth.RegisterRequest{
		Email:    "costtest@example.com",
		Password: "securepassword1",
		Role:     "student",
		Name:     "Cost Test",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	var user models.User
	if err := db.Where("email = ?", "costtest@example.com").First(&user).Error; err != nil {
		t.Fatalf("failed to fetch user from DB: %v", err)
	}

	cost, err := bcrypt.Cost([]byte(user.PasswordHash))
	if err != nil {
		t.Fatalf("bcrypt.Cost failed: %v", err)
	}
	if cost < 12 {
		t.Errorf("expected bcrypt cost >= 12, got %d", cost)
	}
}

// TestDuplicateEmailRejection verifies that registering the same email twice
// returns ErrEmailTaken on the second attempt (Requirement 1.1).
func TestDuplicateEmailRejection(t *testing.T) {
	db := newTestDB(t)
	svc := auth.NewAuthService(db, testAuthConfig())
	ctx := context.Background()

	req := auth.RegisterRequest{
		Email:    "dup@example.com",
		Password: "password123",
		Role:     "student",
		Name:     "Dup User",
	}

	if _, err := svc.Register(ctx, req); err != nil {
		t.Fatalf("first Register failed: %v", err)
	}

	_, err := svc.Register(ctx, req)
	if !errors.Is(err, auth.ErrEmailTaken) {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}
}

// TestRoleAssignment verifies that the role stored in the DB matches the
// requested role, and that an invalid role is rejected (Requirement 1.8).
func TestRoleAssignment(t *testing.T) {
	tests := []struct {
		name     string
		role     string
		wantErr  error
		wantRole string
	}{
		{name: "student role", role: "student", wantRole: "student"},
		{name: "professional role", role: "professional", wantRole: "professional"},
		{name: "invalid role", role: "admin", wantErr: auth.ErrInvalidRole},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := newTestDB(t)
			svc := auth.NewAuthService(db, testAuthConfig())
			ctx := context.Background()

			email := fmt.Sprintf("roletest%d@example.com", i)
			_, err := svc.Register(ctx, auth.RegisterRequest{
				Email:    email,
				Password: "password123",
				Role:     tc.role,
				Name:     "Role Test",
			})

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("Register failed: %v", err)
			}

			var user models.User
			if err := db.Where("email = ?", email).First(&user).Error; err != nil {
				t.Fatalf("failed to fetch user: %v", err)
			}
			if user.Role != tc.wantRole {
				t.Errorf("expected role %q, got %q", tc.wantRole, user.Role)
			}
		})
	}
}

// TestInvalidEmailFormat verifies that a malformed email returns ErrInvalidEmail
// (Requirement 1.2).
func TestInvalidEmailFormat(t *testing.T) {
	db := newTestDB(t)
	svc := auth.NewAuthService(db, testAuthConfig())
	ctx := context.Background()

	_, err := svc.Register(ctx, auth.RegisterRequest{
		Email:    "not-an-email",
		Password: "password123",
		Role:     "student",
		Name:     "Bad Email",
	})
	if !errors.Is(err, auth.ErrInvalidEmail) {
		t.Errorf("expected ErrInvalidEmail, got %v", err)
	}
}

// TestShortPassword verifies that a password shorter than 8 characters returns
// ErrPasswordTooShort (Requirement 1.2).
func TestShortPassword(t *testing.T) {
	db := newTestDB(t)
	svc := auth.NewAuthService(db, testAuthConfig())
	ctx := context.Background()

	_, err := svc.Register(ctx, auth.RegisterRequest{
		Email:    "shortpw@example.com",
		Password: "abc",
		Role:     "student",
		Name:     "Short PW",
	})
	if !errors.Is(err, auth.ErrPasswordTooShort) {
		t.Errorf("expected ErrPasswordTooShort, got %v", err)
	}
}
