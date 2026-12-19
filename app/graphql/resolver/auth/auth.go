package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	model "github.com/tnurhidayah24/golang-migration/app/database/models/auth"
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/auth"
	"golang.org/x/crypto/argon2"
)

const issuer = "golang-migration"
const audience = "graphql"

type Resolver struct {
	repo *repo.Repository
	key  []byte
}
type sessionKey struct{}

type Principal struct {
	UserID    uint64
	Role      string
	SessionID string
}

func CurrentUser(ctx context.Context) (Principal, bool) {
	user, ok := ctx.Value(sessionKey{}).(Principal)
	return user, ok
}

func New(r *repo.Repository, secret string) (*Resolver, error) {
	key, err := hex.DecodeString(secret)
	if err != nil || len(key) != 32 || strings.Trim(secret, secret[:1]) == "" {
		return nil, errors.New("JWT_SECRET must be 32 random bytes encoded as 64 hex characters")
	}
	return &Resolver{repo: r, key: key}, nil
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
func digest(value string) string {
	h := sha256.Sum256([]byte(value))
	return hex.EncodeToString(h[:])
}
func passwordHash(password, salt []byte) []byte {
	return argon2.IDKey(password, salt, 2, 19*1024, 1, 32)
}

func CreateUser(ctx context.Context, r *repo.Repository, email string, password []byte) error {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 || len(password) < 15 || len(password) > 256 {
		return errors.New("enter a valid email and a password of 15-256 bytes")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	return r.CreateUser(ctx, &model.User{Email: email, Salt: salt, PasswordHash: passwordHash(password, salt)})
}

func (a *Resolver) Login(ctx context.Context, email, password string) (any, error) {
	if len(email) > 254 || len(password) > 256 {
		return nil, repo.ErrDenied
	}
	user, err := a.repo.User(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		user.Salt = make([]byte, 16)
	}
	hash := passwordHash([]byte(password), user.Salt)
	if err != nil || subtle.ConstantTimeCompare(hash, user.PasswordHash) != 1 {
		return nil, repo.ErrDenied
	}
	id, err := randomToken()
	if err != nil {
		return nil, err
	}
	refresh, err := randomToken()
	if err != nil {
		return nil, err
	}
	s := model.Session{ID: id, UserID: user.ID, ExpiresAt: time.Now().Add(7 * 24 * time.Hour)}
	if err := a.repo.Start(ctx, s, digest(refresh)); err != nil {
		return nil, err
	}
	return a.tokens(s, refresh)
}

func (a *Resolver) Refresh(ctx context.Context, old string) (any, error) {
	if len(old) != 43 {
		return nil, repo.ErrDenied
	}
	refresh, err := randomToken()
	if err != nil {
		return nil, err
	}
	s, err := a.repo.Rotate(ctx, digest(old), digest(refresh))
	if err != nil {
		return nil, repo.ErrDenied
	}
	return a.tokens(s, refresh)
}

type claims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func (a *Resolver) tokens(s model.Session, refresh string) (any, error) {
	now := time.Now().Truncate(time.Second)
	end := now.Add(15 * time.Minute)
	if s.ExpiresAt.Before(end) {
		end = s.ExpiresAt.Truncate(time.Second)
	}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{SessionID: s.ID, RegisteredClaims: jwt.RegisteredClaims{
		Subject: strconv.FormatUint(s.UserID, 10), Issuer: issuer, Audience: jwt.ClaimStrings{audience},
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(end),
		ID: digest(refresh),
	}}).SignedString(a.key)
	if err != nil {
		return nil, err
	}
	return map[string]any{"access_token": access, "refresh_token": refresh, "expires_in": int(end.Sub(now).Seconds())}, nil
}

func (a *Resolver) Authenticate(ctx context.Context, raw string) (context.Context, error) {
	var c claims
	token, err := jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return a.key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithIssuedAt())
	if err != nil || !token.Valid {
		return nil, repo.ErrDenied
	}
	uid, err := strconv.ParseUint(c.Subject, 10, 64)
	if err != nil || c.SessionID == "" {
		return nil, repo.ErrDenied
	}
	role, err := a.repo.ActiveRole(ctx, c.SessionID, uid)
	if err != nil || role == "" {
		return nil, repo.ErrDenied
	}
	user := Principal{UserID: uid, Role: role, SessionID: c.SessionID}
	return context.WithValue(ctx, sessionKey{}, user), nil
}

func (a *Resolver) Logout(ctx context.Context) (any, error) {
	user, ok := CurrentUser(ctx)
	if !ok {
		return nil, repo.ErrDenied
	}
	if err := a.repo.Revoke(ctx, user.SessionID); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}
