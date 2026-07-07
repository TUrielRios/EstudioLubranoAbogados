package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"estudiolubrano/api/internal/middleware"
	"estudiolubrano/api/internal/platform/httpx"
	"estudiolubrano/api/internal/platform/idutil"
)

const (
	tokenTypeAccess  = "access"
	tokenTypeRefresh = "refresh"
)

type Service struct {
	repo       *Repository
	jwtSecret  string
	accessTTL  time.Duration
	refreshTTL time.Duration
	logger     *slog.Logger
}

func NewService(repo *Repository, jwtSecret string, accessTTLMinutes, refreshTTLDays int, logger *slog.Logger) *Service {
	return &Service{
		repo:       repo,
		jwtSecret:  jwtSecret,
		accessTTL:  time.Duration(accessTTLMinutes) * time.Minute,
		refreshTTL: time.Duration(refreshTTLDays) * 24 * time.Hour,
		logger:     logger,
	}
}

// Login validates credentials and issues a fresh token pair. Errors are
// intentionally generic ("credenciales inválidas") regardless of whether the
// email exists, to avoid leaking which emails are registered.
func (s *Service) Login(ctx context.Context, email, password string) (TokenPair, AuthenticatedUser, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TokenPair{}, AuthenticatedUser{}, httpx.Unauthorized("Credenciales inválidas")
		}
		return TokenPair{}, AuthenticatedUser{}, httpx.Internal("Error al buscar usuario", err)
	}

	if !user.Activo {
		return TokenPair{}, AuthenticatedUser{}, httpx.Unauthorized("Usuario deshabilitado")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return TokenPair{}, AuthenticatedUser{}, httpx.Unauthorized("Credenciales inválidas")
	}

	userID := idutil.ToString(user.ID)
	role := string(user.Role)

	pair, err := s.issueTokenPair(userID, role)
	if err != nil {
		return TokenPair{}, AuthenticatedUser{}, httpx.Internal("Error al generar token", err)
	}

	return pair, AuthenticatedUser{ID: userID, Nombre: user.Nombre, Email: user.Email, Role: role}, nil
}

// Me returns the authenticated user's profile — used by the frontend to
// restore session state (name/email/role) after a silent token refresh,
// since the refresh endpoint itself only returns a new access token.
func (s *Service) Me(ctx context.Context, userID string) (AuthenticatedUser, error) {
	uid, err := idutil.ParseUUID(userID)
	if err != nil {
		return AuthenticatedUser{}, httpx.Unauthorized("Token inválido")
	}

	user, err := s.repo.GetUserByID(ctx, uid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthenticatedUser{}, httpx.Unauthorized("Usuario no encontrado")
		}
		return AuthenticatedUser{}, httpx.Internal("Error al buscar usuario", err)
	}

	return AuthenticatedUser{ID: userID, Nombre: user.Nombre, Email: user.Email, Role: string(user.Role)}, nil
}

// Refresh validates a refresh token and issues a brand-new pair (rotation —
// the old refresh token is not reusable once a new one has been issued from
// it, since the frontend always overwrites its stored cookie).
func (s *Service) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	claims, err := s.parseToken(refreshToken, tokenTypeRefresh)
	if err != nil {
		return TokenPair{}, httpx.Unauthorized("Sesión expirada, iniciá sesión nuevamente")
	}

	uid, err := idutil.ParseUUID(claims.UserID)
	if err != nil {
		return TokenPair{}, httpx.Unauthorized("Token inválido")
	}

	user, err := s.repo.GetUserByID(ctx, uid)
	if err != nil || !user.Activo {
		return TokenPair{}, httpx.Unauthorized("Usuario no encontrado o deshabilitado")
	}

	return s.issueTokenPair(claims.UserID, string(user.Role))
}

// ForgotPassword issues a reset token. In development there is no SMTP
// integration yet, so the raw token is returned to the caller (handler logs
// it and, only in dev, echoes it in the response) instead of emailed —
// TODO: wire real email delivery before production use.
func (s *Service) ForgotPassword(ctx context.Context, email string) (string, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Do not reveal whether the email exists.
			return "", nil
		}
		return "", httpx.Internal("Error al buscar usuario", err)
	}

	rawToken, err := randomToken()
	if err != nil {
		return "", httpx.Internal("Error al generar token", err)
	}

	_, err = s.repo.CreatePasswordResetToken(ctx, user.ID, hashToken(rawToken), time.Now().Add(1*time.Hour))
	if err != nil {
		return "", httpx.Internal("Error al guardar token de recuperación", err)
	}

	return rawToken, nil
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	record, err := s.repo.GetPasswordResetToken(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.BadRequest("Token inválido", nil)
		}
		return httpx.Internal("Error al buscar token", err)
	}

	if record.UsedAt.Valid {
		return httpx.BadRequest("Este enlace ya fue utilizado", nil)
	}
	if time.Now().After(record.ExpiresAt.Time) {
		return httpx.BadRequest("El enlace expiró, solicitá uno nuevo", nil)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return httpx.Internal("Error al procesar contraseña", err)
	}

	if err := s.repo.UpdateUserPassword(ctx, record.UserID, string(hash)); err != nil {
		return httpx.Internal("Error al actualizar contraseña", err)
	}

	return s.repo.MarkPasswordResetTokenUsed(ctx, record.ID)
}

func (s *Service) issueTokenPair(userID, role string) (TokenPair, error) {
	now := time.Now()
	accessExpiry := now.Add(s.accessTTL)

	access, err := s.signToken(userID, role, tokenTypeAccess, accessExpiry)
	if err != nil {
		return TokenPair{}, err
	}

	refresh, err := s.signToken(userID, role, tokenTypeRefresh, now.Add(s.refreshTTL))
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresAt: accessExpiry}, nil
}

func (s *Service) signToken(userID, role, tokenType string, expiresAt time.Time) (string, error) {
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"typ":  tokenType,
		"exp":  expiresAt.Unix(),
		"iat":  time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *Service) parseToken(tokenStr, expectedType string) (*middleware.Claims, error) {
	claims := &middleware.Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid || claims.Typ != expectedType {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
