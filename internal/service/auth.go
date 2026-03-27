package service

import (
	"context"
	"fmt"
	"secure-api-saas/internal/config"
	"secure-api-saas/internal/model"
	"secure-api-saas/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

const (
	accessTokenType  = "access"
	refreshTokenType = "refresh"
)

// TokenPair holds both access and refresh tokens.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AuthService struct {
	users repository.UserRepository
	rdb   *redis.Client
	cfg   *config.Config
}

func NewAuthService(users repository.UserRepository, rdb *redis.Client, cfg *config.Config) *AuthService {
	return &AuthService{users: users, rdb: rdb, cfg: cfg}
}

func (s *AuthService) Register(ctx context.Context, email, name, password string) (*model.User, error) {
	if _, err := s.users.FindByEmail(email); err == nil {
		return nil, ErrAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{Email: email, Name: name, Password: string(hash)}
	if err := s.users.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	user, err := s.users.FindByEmail(email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.GenerateTokenPair(user)
}

func (s *AuthService) GenerateTokenPair(user *model.User) (*TokenPair, error) {
	access, err := s.generateToken(user, accessTokenType, s.cfg.AccessDuration)
	if err != nil {
		return nil, err
	}

	refresh, err := s.generateToken(user, refreshTokenType, s.cfg.RefreshDuration)
	if err != nil {
		return nil, err
	}

	if err := s.rdb.Set(context.Background(), refreshKey(user.ID, refresh), "valid", time.Duration(s.cfg.RefreshDuration)*time.Minute).Err(); err != nil {
		return nil, err
	}

	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *AuthService) generateToken(user *model.User, tokenType string, ttlMinutes int) (string, error) {
	jti := uuid.NewString()
	expires := time.Now().Add(time.Duration(ttlMinutes) * time.Minute)
	claims := jwt.MapClaims{
		"sub":       user.ID,
		"email":     user.Email,
		"tenant_id": user.TenantID,
		"type":      tokenType,
		"jti":       jti,
		"exp":       expires.Unix(),
		"iat":       time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func (s *AuthService) parseToken(tokenStr, expectedType string) (jwt.MapClaims, error) {
	parsed, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrInvalidToken
	}

	if tokenType, _ := claims["type"].(string); tokenType != expectedType {
		return nil, ErrInvalidToken
	}

	jti, _ := claims["jti"].(string)
	if jti == "" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

func (s *AuthService) ValidateAccessToken(tokenStr string) (*model.User, error) {
	claims, err := s.parseToken(tokenStr, accessTokenType)
	if err != nil {
		return nil, err
	}

	jti, _ := claims["jti"].(string)
	if rev, _ := s.rdb.Get(context.Background(), revokeKey(jti)).Result(); rev == "revoked" {
		return nil, ErrTokenRevoked
	}

	idFloat, ok := claims["sub"].(float64)
	if !ok {
		return nil, ErrInvalidToken
	}

	user, err := s.users.FindByID(uint(idFloat))
	if err != nil {
		return nil, ErrInvalidToken
	}

	return user, nil
}

func (s *AuthService) RefreshTokens(refreshToken string) (*TokenPair, error) {
	claims, err := s.parseToken(refreshToken, refreshTokenType)
	if err != nil {
		return nil, err
	}

	userID, ok := claims["sub"].(float64)
	if !ok {
		return nil, ErrInvalidToken
	}

	stored, err := s.rdb.Get(context.Background(), refreshKey(uint(userID), refreshToken)).Result()
	if err != nil || stored != "valid" {
		return nil, ErrInvalidToken
	}

	if err := s.rdb.Del(context.Background(), refreshKey(uint(userID), refreshToken)).Err(); err != nil {
		return nil, err
	}

	u, err := s.users.FindByID(uint(userID))
	if err != nil {
		return nil, ErrInvalidToken
	}

	pair, err := s.GenerateTokenPair(u)
	if err != nil {
		return nil, err
	}

	return pair, nil
}

func (s *AuthService) RevokeAccessToken(tokenStr string) error {
	claims, err := s.parseToken(tokenStr, accessTokenType)
	if err != nil {
		return err
	}

	jti, _ := claims["jti"].(string)
	if jti == "" {
		return ErrInvalidToken
	}

	expiresAt := time.Unix(int64(claims["exp"].(float64)), 0)
	if err := s.rdb.Set(context.Background(), revokeKey(jti), "revoked", time.Until(expiresAt)).Err(); err != nil {
		return err
	}

	return nil
}

func refreshKey(userID uint, token string) string {
	return fmt.Sprintf("refresh:%d:%s", userID, token)
}

func revokeKey(jti string) string {
	return fmt.Sprintf("revoked:%s", jti)
}

var (
	ErrAlreadyExists      = echoError("user already exists")
	ErrInvalidCredentials = echoError("invalid credentials")
	ErrInvalidToken       = echoError("invalid token")
	ErrTokenRevoked       = echoError("token revoked")
)

func echoError(msg string) error {
	return &Error{Message: msg}
}

// Error provides simple error wrapper with message.
type Error struct {
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }
