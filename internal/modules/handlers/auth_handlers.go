package handlers

import (
	"context"
	"net/http"
	"os"
	"time"

	"family-restaurant-golang/internal/modules/models"
	"family-restaurant-golang/internal/modules/repositories"
	"family-restaurant-golang/internal/utils"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthHandler struct {
	UserRepo         *repositories.UserRepository
	RefreshTokenRepo *repositories.RefreshTokenRepository
}

var (
	accessTokenExpire  time.Duration
	refreshTokenExpire time.Duration
	sessionExpire      time.Duration
)

func NewAuthHandler(db *mongo.Database) *AuthHandler {

	accessTokenExpire = mustParseDuration("ACCESS_TOKEN_EXPIRE")
	refreshTokenExpire = mustParseDuration("REFRESH_TOKEN_EXPIRE")
	sessionExpire = mustParseDuration("SESSION_EXPIRE")

	return &AuthHandler{
		UserRepo:         repositories.NewUserRepository(db),
		RefreshTokenRepo: repositories.NewRefreshTokenRepository(db),
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type TokenResponse struct {
	AccessToken   string    `json:"access_token"`
	RefreshToken  string    `json:"refresh_token"`
	TokenType     string    `json:"token_type"`
	ExpiresIn     int       `json:"expires_in"`
	RefreshExpiry time.Time `json:"refresh_expires_at"`
}

func mustParseDuration(key string) time.Duration {
	duration, err := time.ParseDuration(os.Getenv(key))
	if err != nil || duration <= 0 {
		panic("Invalid environment variable: " + key)
	}
	return duration
}

// LOGIN
func (ctrl *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	user, err := ctrl.UserRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Email hoặc mật khẩu không chính xác"})
		return
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Email hoặc mật khẩu không chính xác"})
		return
	}

	if user.Status != "active" || user.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"message": "Tài khoản không có quyền truy cập"})
		return
	}

	now := time.Now()

	absoluteExpiry := now.Add(sessionExpire)
	refreshExpiry := now.Add(refreshTokenExpire)

	accessToken, err := utils.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot generate access token"})
		return
	}

	refreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot generate refresh token"})
		return
	}

	refreshRecord := models.RefreshToken{
		UserID:            user.ID,
		FamilyID:          primitive.NewObjectID(),
		TokenHash:         utils.HashRefreshToken(refreshToken),
		ExpiresAt:         refreshExpiry,
		AbsoluteExpiresAt: absoluteExpiry,
		CreatedAt:         now,
	}

	if err := ctrl.RefreshTokenRepo.Create(ctx, &refreshRecord); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot save refresh token"})
		return
	}

	c.JSON(http.StatusOK, TokenResponse{
		AccessToken:   accessToken,
		RefreshToken:  refreshToken,
		TokenType:     "Bearer",
		ExpiresIn:     int(accessTokenExpire.Seconds()),
		RefreshExpiry: refreshExpiry,
	})
}

// REFRESH TOKEN
func (ctrl *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	now := time.Now()
	tokenHash := utils.HashRefreshToken(req.RefreshToken)

	oldToken, err := ctrl.RefreshTokenRepo.FindByHash(ctx, tokenHash)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Refresh token không hợp lệ hoặc đã hết hạn"})
		return
	}

	// Phát hiện Refresh Token cũ bị sử dụng lại.
	if oldToken.RevokedAt != nil {
		_ = ctrl.RefreshTokenRepo.RevokeFamily(ctx, oldToken.FamilyID, now)
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Refresh token đã được sử dụng hoặc bị thu hồi"})
		return
	}

	if !oldToken.ExpiresAt.After(now) || !oldToken.AbsoluteExpiresAt.After(now) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Phiên đăng nhập đã hết hạn"})
		return
	}

	user, err := ctrl.UserRepo.FindByID(ctx, oldToken.UserID)
	if err != nil || user.Status != "active" || user.Role != "admin" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Tài khoản không hợp lệ"})
		return
	}

	accessToken, err := utils.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot generate access token"})
		return
	}

	newRefreshToken, err := utils.GenerateRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot generate refresh token"})
		return
	}

	// Thu hồi Refresh Token cũ trước khi cấp token mới.
	revoked, err := ctrl.RefreshTokenRepo.Revoke(ctx, tokenHash, now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot rotate refresh token"})
		return
	}

	if !revoked {
		_ = ctrl.RefreshTokenRepo.RevokeFamily(ctx, oldToken.FamilyID, now)
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Refresh token không còn hợp lệ"})
		return
	}

	newExpiry := now.Add(refreshTokenExpire)

	if newExpiry.After(oldToken.AbsoluteExpiresAt) {
		newExpiry = oldToken.AbsoluteExpiresAt
	}

	newRecord := models.RefreshToken{
		UserID:            oldToken.UserID,
		FamilyID:          oldToken.FamilyID,
		TokenHash:         utils.HashRefreshToken(newRefreshToken),
		ExpiresAt:         newExpiry,
		AbsoluteExpiresAt: oldToken.AbsoluteExpiresAt,
		CreatedAt:         now,
	}

	if err := ctrl.RefreshTokenRepo.Create(ctx, &newRecord); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Cannot save new refresh token"})
		return
	}

	c.JSON(http.StatusOK, TokenResponse{
		AccessToken:   accessToken,
		RefreshToken:  newRefreshToken,
		TokenType:     "Bearer",
		ExpiresIn:     int(accessTokenExpire.Seconds()),
		RefreshExpiry: newExpiry,
	})
}
