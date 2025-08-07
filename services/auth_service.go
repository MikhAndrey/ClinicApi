package services

import (
	"errors"

	"golang.org/x/crypto/bcrypt"

	"clinicapi/auth"
	"clinicapi/repositories"
)

type AuthService struct {
	UserRepo   *repositories.UserRepository
	TokenStore *auth.TokenStore
}

func NewAuthService(userRepo *repositories.UserRepository, tokenStore *auth.TokenStore) *AuthService {
	return &AuthService{UserRepo: userRepo, TokenStore: tokenStore}
}

func (s *AuthService) Login(username, password string) (accessToken, refreshToken string, err error) {
	user, err := s.UserRepo.FindWithRoles(username)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return "", "", errors.New("invalid credentials")
	}

	permSet := make(map[string]struct{})
	for _, role := range user.Roles {
		for _, perm := range role.Permissions {
			permSet[perm.Name] = struct{}{}
		}
	}
	var perms []string
	for p := range permSet {
		perms = append(perms, p)
	}

	accessToken, refreshToken, err = auth.GenerateTokens(user.ID, perms)
	if err != nil {
		return "", "", err
	}
	s.TokenStore.Save(user.ID, refreshToken)
	return
}

func (s *AuthService) Refresh(userID int64, oldToken string) (accessToken, refreshToken string, err error) {
	stored, ok := s.TokenStore.Get(userID)
	if !ok || stored != oldToken {
		return "", "", errors.New("refresh token invalid")
	}

	claims, err := auth.VerifyRefreshToken(oldToken)
	if err != nil {
		return "", "", err
	}

	username, err := s.UserRepo.FindNameByUserId(claims.UserID)
	if err != nil {
		return "", "", errors.New("user not found")
	}

	user, err := s.UserRepo.FindWithRoles(*username)
	if err != nil {
		return "", "", errors.New("user not found")
	}

	permSet := make(map[string]struct{})
	for _, role := range user.Roles {
		for _, perm := range role.Permissions {
			permSet[perm.Name] = struct{}{}
		}
	}
	var perms []string
	for p := range permSet {
		perms = append(perms, p)
	}

	return auth.GenerateTokens(user.ID, perms)
}
