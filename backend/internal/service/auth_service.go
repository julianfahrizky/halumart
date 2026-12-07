package service

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"halumart/backend/internal/config"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/hash"
	jwtpkg "halumart/backend/internal/pkg/jwt"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/repository"
)

type AuthTokens struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"-"`
	RefreshExpiresAt time.Time `json:"-"`
}

type AuthResult struct {
	User        *domain.User   `json:"user"`
	Wallet      *domain.Wallet `json:"wallet,omitempty"`
	AccessToken string         `json:"access_token"`
	Tokens      AuthTokens     `json:"-"`
}

type AuthService struct {
	repo *repository.AuthRepository
	cfg  config.Config
}

func NewAuthService(repo *repository.AuthRepository, cfg config.Config) *AuthService {
	return &AuthService{repo: repo, cfg: cfg}
}

func (s *AuthService) Register(ctx context.Context, name, email, password, userAgent, ip string) (*AuthResult, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	name = strings.TrimSpace(name)

	pwHash, err := hash.HashPassword(password)
	if err != nil {
		return nil, err
	}

	bonus := s.repo.GetSignupBonus(ctx)
	user, wallet, err := s.repo.RegisterUser(ctx, name, email, pwHash, bonus)
	if err != nil {
		return nil, err
	}

	tokens, err := s.issueTokens(ctx, user, userAgent, ip)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:        user,
		Wallet:      wallet,
		AccessToken: tokens.AccessToken,
		Tokens:      tokens,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password, userAgent, ip string) (*AuthResult, error) {
	user, err := s.repo.FindByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return nil, err
	}

	if !hash.CheckPassword(password, user.PasswordHash) {
		return nil, response.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi salah.", nil)
	}
	if user.Status != "active" {
		return nil, response.NewAppError(http.StatusForbidden, "ACCOUNT_SUSPENDED", "Akun Anda sedang ditangguhkan oleh admin.", nil)
	}

	tokens, err := s.issueTokens(ctx, user, userAgent, ip)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:        user,
		AccessToken: tokens.AccessToken,
		Tokens:      tokens,
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, rawRefresh, userAgent, ip string) (*AuthResult, error) {
	if rawRefresh == "" {
		return nil, response.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "Refresh token tidak ditemukan.", nil)
	}

	oldHash := jwtpkg.HashToken(rawRefresh)
	newRaw, newHash, err := jwtpkg.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	exp := time.Now().Add(s.cfg.RefreshTokenTTL)

	user, err := s.repo.RotateRefreshToken(ctx, oldHash, newHash, userAgent, ip, exp)
	if err != nil {
		return nil, err
	}

	accessToken, err := jwtpkg.GenerateAccessToken(s.cfg.JWTAccessSecret, s.cfg.JWTAccessTTL, user.ID, user.Role, user.TokenVersion)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:        user,
		AccessToken: accessToken,
		Tokens: AuthTokens{
			AccessToken:      accessToken,
			RefreshToken:     newRaw,
			RefreshExpiresAt: exp,
		},
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawRefresh string) error {
	if rawRefresh == "" {
		return nil
	}
	return s.repo.RevokeRefreshToken(ctx, jwtpkg.HashToken(rawRefresh))
}

func (s *AuthService) Me(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return s.repo.FindByID(ctx, userID)
}

func (s *AuthService) issueTokens(ctx context.Context, user *domain.User, userAgent, ip string) (AuthTokens, error) {
	accessToken, err := jwtpkg.GenerateAccessToken(s.cfg.JWTAccessSecret, s.cfg.JWTAccessTTL, user.ID, user.Role, user.TokenVersion)
	if err != nil {
		return AuthTokens{}, err
	}

	rawRefresh, hashRefresh, err := jwtpkg.GenerateRefreshToken()
	if err != nil {
		return AuthTokens{}, err
	}
	exp := time.Now().Add(s.cfg.RefreshTokenTTL)
	if err := s.repo.StoreRefreshToken(ctx, user.ID, hashRefresh, userAgent, ip, exp); err != nil {
		return AuthTokens{}, err
	}

	return AuthTokens{
		AccessToken:      accessToken,
		RefreshToken:     rawRefresh,
		RefreshExpiresAt: exp,
	}, nil
}

