// Package auth implements user registration, login, and token refresh.
// Requirements: 1.1, 1.2, 1.3, 1.4, 1.6, 1.7, 1.8, 12.2
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"time"

	"ai-education-platform/config"
	"ai-education-platform/internal/db/models"
	"ai-education-platform/internal/middleware"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"gorm.io/gorm"
)

// bcryptCost is the work factor used when hashing passwords (Requirement 12.2).
const bcryptCost = 12

// ValidRoles is the set of roles a user may be assigned at registration (Requirement 1.8).
var ValidRoles = map[string]bool{
	"student":      true,
	"professional": true,
}

// ─── Request / Response types ─────────────────────────────────────────────────

// RegisterRequest is the payload for POST /auth/register.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"` // "student" | "professional"
	Name     string `json:"name"`
}

// LoginRequest is the payload for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// TokenPair is returned on successful register / login / refresh.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// ─── Sentinel errors ──────────────────────────────────────────────────────────

var (
	ErrInvalidEmail        = errors.New("invalid email format")
	ErrPasswordTooShort    = errors.New("password must be at least 8 characters")
	ErrInvalidRole         = errors.New("role must be 'student' or 'professional'")
	ErrEmailTaken          = errors.New("email already registered")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

// ─── Service interface ────────────────────────────────────────────────────────

// AuthService defines the auth operations exposed to HTTP handlers.
type AuthService interface {
	Register(ctx context.Context, req RegisterRequest) (*TokenPair, error)
	Login(ctx context.Context, req LoginRequest) (*TokenPair, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
	GoogleOAuthCallback(ctx context.Context, code string, role string) (*TokenPair, error)
	GoogleAuthURL(state string) string
}

// ─── Implementation ───────────────────────────────────────────────────────────

type authService struct {
	db          *gorm.DB
	cfg         *config.AuthConfig
	oauthConfig *oauth2.Config
}

// NewAuthService constructs an AuthService backed by the given DB and config.
func NewAuthService(db *gorm.DB, cfg *config.AuthConfig) AuthService {
	return &authService{db: db, cfg: cfg}
}

// NewAuthServiceWithGoogle constructs an AuthService with Google OAuth2 support.
func NewAuthServiceWithGoogle(db *gorm.DB, cfg *config.AuthConfig, googleCfg *config.GoogleConfig) AuthService {
	oauthCfg := &oauth2.Config{
		ClientID:     googleCfg.ClientID,
		ClientSecret: googleCfg.ClientSecret,
		RedirectURL:  googleCfg.RedirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}
	return &authService{db: db, cfg: cfg, oauthConfig: oauthCfg}
}

// Register validates input, hashes the password, persists the user, and returns a token pair.
// Requirement 1.1, 1.2, 1.8, 12.2
func (s *authService) Register(ctx context.Context, req RegisterRequest) (*TokenPair, error) {
	// Validate email (Requirement 1.2)
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return nil, ErrInvalidEmail
	}

	// Validate password length (Requirement 1.2)
	if len(req.Password) < 8 {
		return nil, ErrPasswordTooShort
	}

	// Validate role (Requirement 1.8)
	if !ValidRoles[req.Role] {
		return nil, ErrInvalidRole
	}

	// Check for duplicate email
	var existing models.User
	if err := s.db.WithContext(ctx).Where("email = ?", req.Email).First(&existing).Error; err == nil {
		return nil, ErrEmailTaken
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Hash password with bcrypt cost >= 12 (Requirement 12.2)
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         req.Role,
		Name:         req.Name,
	}
	if err := s.db.WithContext(ctx).Create(&user).Error; err != nil {
		return nil, err
	}

	return s.issueTokenPair(ctx, &user)
}

// Login verifies credentials and returns a token pair.
// Returns ErrInvalidCredentials for both wrong email and wrong password (Requirement 1.4).
func (s *authService) Login(ctx context.Context, req LoginRequest) (*TokenPair, error) {
	var user models.User
	if err := s.db.WithContext(ctx).Where("email = ?", req.Email).First(&user).Error; err != nil {
		// Do not reveal whether the email exists (Requirement 1.4)
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		// Do not reveal whether the password was wrong (Requirement 1.4)
		return nil, ErrInvalidCredentials
	}

	return s.issueTokenPair(ctx, &user)
}

// RefreshToken validates a refresh token from the DB and issues a new access token.
// Requirements 1.6, 1.7
func (s *authService) RefreshToken(ctx context.Context, refreshTokenStr string) (*TokenPair, error) {
	var rt models.RefreshToken
	if err := s.db.WithContext(ctx).Where("token = ?", refreshTokenStr).First(&rt).Error; err != nil {
		return nil, ErrInvalidRefreshToken
	}

	// Check expiry (Requirement 1.7)
	if time.Now().After(rt.ExpiresAt) {
		// Clean up expired token
		s.db.WithContext(ctx).Delete(&rt)
		return nil, ErrInvalidRefreshToken
	}

	var user models.User
	if err := s.db.WithContext(ctx).First(&user, rt.UserID).Error; err != nil {
		return nil, ErrInvalidRefreshToken
	}

	// Rotate: delete old refresh token and issue a new pair
	s.db.WithContext(ctx).Delete(&rt)
	return s.issueTokenPair(ctx, &user)
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

// issueTokenPair creates a signed access token and a random refresh token stored in DB.
func (s *authService) issueTokenPair(ctx context.Context, user *models.User) (*TokenPair, error) {
	// Access token (Requirement 1.3: 15 min expiry)
	accessExpiry := time.Now().Add(s.cfg.AccessTokenExpiry)
	claims := middleware.Claims{
		UserID: user.ID,
		Role:   user.Role,
		Name:   user.Name,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, err
	}

	// Refresh token: random 32-byte hex string stored in DB (Requirement 1.6, 1.7)
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return nil, err
	}
	refreshTokenStr := hex.EncodeToString(rawBytes)

	rt := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenStr,
		ExpiresAt: time.Now().Add(s.cfg.RefreshTokenExpiry),
	}
	if err := s.db.WithContext(ctx).Create(&rt).Error; err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
	}, nil
}

// GoogleAuthURL returns the Google OAuth2 consent screen URL for the given state.
func (s *authService) GoogleAuthURL(state string) string {
	if s.oauthConfig == nil {
		return ""
	}
	// prompt=select_account forces Google to always show the account picker,
	// even if the user has a cached session.
	url := s.oauthConfig.AuthCodeURL(state, oauth2.SetAuthURLParam("prompt", "select_account"))
	log.Printf("[oauth] redirect_uri configured as: %s", s.oauthConfig.RedirectURL)
	log.Printf("[oauth] auth URL: %s", url)
	return url
}

// googleUserInfo holds the fields we care about from Google's userinfo endpoint.
type googleUserInfo struct {
	Sub   string `json:"sub"` // Google's stable user ID
	Email string `json:"email"`
	Name  string `json:"name"`
}

// GoogleOAuthCallback exchanges the OAuth2 code for tokens, fetches the user's
// Google profile, and creates-or-retrieves the platform user.
// The role param is used only when creating a brand-new user.
// Requirement 1.5
func (s *authService) GoogleOAuthCallback(ctx context.Context, code string, role string) (*TokenPair, error) {
	if s.oauthConfig == nil {
		return nil, fmt.Errorf("google oauth not configured")
	}

	// Exchange authorization code for Google tokens.
	googleToken, err := s.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("oauth2 code exchange failed: %w", err)
	}

	// Fetch user info from Google.
	client := s.oauthConfig.Client(ctx, googleToken)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v3/userinfo")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch google user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("google userinfo returned %d: %s", resp.StatusCode, body)
	}

	var info googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("failed to decode google user info: %w", err)
	}

	// Create-or-retrieve user: match by GoogleID first, then by email.
	var user models.User
	err = s.db.WithContext(ctx).Where("google_id = ?", info.Sub).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Try matching by email (user may have registered with password before).
		err = s.db.WithContext(ctx).Where("email = ?", info.Email).First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// New user — create with the requested role (default: "student").
			if role != "professional" {
				role = "student"
			}
			user = models.User{
				Email:    info.Email,
				GoogleID: info.Sub,
				Name:     info.Name,
				Role:     role,
			}
			if err := s.db.WithContext(ctx).Create(&user).Error; err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		} else {
			// Existing email-based user — link their Google ID.
			if err := s.db.WithContext(ctx).Model(&user).Update("google_id", info.Sub).Error; err != nil {
				return nil, err
			}
		}
	} else if err != nil {
		return nil, err
	}

	return s.issueTokenPair(ctx, &user)
}
