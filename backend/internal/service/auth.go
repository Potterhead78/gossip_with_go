package service

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"naveena/gossip_with_go/internal/model"
	"naveena/gossip_with_go/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const sessionDuration = 24 * time.Hour

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,30}$`)

type Auth struct {
	store *repository.Store
	key   []byte
	hash  []byte
}

func (a *Auth) Register(ctx context.Context, username, password string) (model.User, error) {
	username = strings.TrimSpace(username)

	if !usernamePattern.MatchString(username) {
		return model.User{}, errors.New("Username must only contain 3-30 letters, numbers, or underscores.")
	}

	if (len(password) < 8) || (len(password) > 72) {
		return model.User{}, errors.New("Password must be 8-72 characters.")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, err
	}
	return a.store.CreateUser(ctx, username, string(hash))
}

func (a *Auth) Login(ctx context.Context, username, password string) (model.User, string, time.Time, error) {
	u, err := a.store.UserByName(ctx, strings.TrimSpace(username))

	if err != nil {
		return model.User{}, "", time.Time{}, err
	}

	hash := []byte(u.PasswordHash)
	passwordErr := bcrypt.CompareHashAndPassword(hash, []byte(password))

	if passwordErr != nil {
		return model.User{}, "", time.Time{}, errors.New("Incorrect username or password.")
	}

	jti := uuid.NewString()
	now := time.Now().UTC()
	expires := now.Add(sessionDuration)
	claims := jwt.MapClaims{
		"iss": "gossip",
		"sub": strconv.Itoa(u.UserID),
		"aud": "user",
		"exp": expires.Unix(),
		"nbf": now.Unix(),
		"iat": now.Unix(),
		"jti": jti,
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.key)

	if err != nil {
		return model.User{}, "", time.Time{}, err
	}

	err = a.store.CreateSession(ctx, jti, u.UserID, expires)
	if err != nil {
		return model.User{}, "", time.Time{}, err
	}

	return u, token, expires, nil
}

func (a *Auth) Logout(ctx context.Context, p model.UserSession) error {
	return a.store.RevokeSession(ctx, p.JTI, p.UserID)
}

func (a *Auth) CurrentUser(ctx context.Context, userID int) (model.User, error) {
	return a.store.UserByID(ctx, userID)
}

func (a *Auth) Authenticate(ctx context.Context, raw string) error {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}

			return a.key, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer("gossip"),
		jwt.WithAudience("user"),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || !token.Valid || claims.ID == "" {
		return errors.New("You are not authenticated")
	}

	parsedID, err := strconv.ParseInt(claims.Subject, 10, 32)
	if err != nil || parsedID < 1 {
		return errors.New("You are not authenticated")
	}

	id := int(parsedID)
	_, err = uuid.Parse(claims.ID)
	if err != nil {
		return errors.New("You are not authenticated")
	}

	active, err := a.store.SessionActive(ctx, claims.ID, id)
	if err != nil {
		return err
	}
	if !active {
		return errors.New("You are not authenticated")
	}

	return nil
}
