package utils

import (
	"errors"
	"fmt"
	"strings"

	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

var (
	ErrUserNotAuthenticated    = errors.New("usuário não autenticado")
	ErrUserEmailNotFound       = errors.New("email do usuário não encontrado")
	ErrUserPermissionsNotFound = errors.New("permissões do usuário não encontradas")
	ErrInvalidUserID           = errors.New("ID do usuário inválido")
	ErrInvalidUserEmail        = errors.New("email do usuário inválido")
	ErrInvalidUserPermissions  = errors.New("permissões do usuário inválidas")
	ErrInvalidToken            = errors.New("token inválido")
)

func ExtractTokenFromHeader(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", ErrUserNotAuthenticated
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", ErrInvalidToken
	}

	return parts[1], nil
}

func ParseToken(tokenString string, secretKey []byte) (*models.UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &models.UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de assinatura inesperado: %v", token.Header["alg"])
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*models.UserClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}

func GetUserClaims(c *gin.Context) (*models.UserClaims, error) {
	claims, exists := c.Get("userClaims")
	if !exists {
		return nil, errors.New("no user claims found in context")
	}

	userClaims, ok := claims.(*models.UserClaims)
	if !ok {
		return nil, errors.New("invalid user claims type")
	}

	return userClaims, nil
}
