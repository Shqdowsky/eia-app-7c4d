package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	tokenLifetime = 24 * time.Hour
	maxEmail      = 254
	minPassword   = 8
	maxPassword   = 72
)

type Repository interface {
	Create(ctx context.Context, email, passwordHash string) (int64, error)
	ByEmail(ctx context.Context, email string) (User, string, error)
	ByID(ctx context.Context, id int64) (User, error)
}

type Service struct {
	repo   Repository
	secret []byte
	// dummyHash is compared for unknown emails, so they take as long as a wrong password.
	dummyHash []byte
}

func NewService(repo Repository, secret string) *Service {
	// Cannot fail: the input is short and the cost is valid.
	dummy, _ := bcrypt.GenerateFromPassword([]byte("dummy password"), bcrypt.DefaultCost)
	return &Service{repo: repo, secret: []byte(secret), dummyHash: dummy}
}

func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	email = normalizeEmail(email)
	if !validEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if len(password) < minPassword || len(password) > maxPassword {
		return User{}, ErrInvalidPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	id, err := s.repo.Create(ctx, email, string(hash))
	if err != nil {
		return User{}, err
	}
	return User{ID: id, Email: email}, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (User, error) {
	email = normalizeEmail(email)
	user, hash, err := User{}, "", ErrNotFound
	if validEmail(email) {
		user, hash, err = s.repo.ByEmail(ctx, email)
	}
	if errors.Is(err, ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, err
	}
	// bcrypt ignores everything past 72 bytes, so a longer password must not match.
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || len(password) > maxPassword {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

func (s *Service) User(ctx context.Context, id int64) (User, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) IssueToken(userID int64) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
	}).SignedString(s.secret)
}

// ParseToken returns the user id of a valid token. Only HS256 is accepted, and exp is required.
func (s *Service) ParseToken(token string) (int64, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired())
	if err != nil {
		return 0, fmt.Errorf("parse token: %w", err)
	}
	return strconv.ParseInt(claims.Subject, 10, 64)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validEmail accepts a bare address only, not forms like "Name <a@b.com>".
func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && utf8.RuneCountInString(email) <= maxEmail
}
