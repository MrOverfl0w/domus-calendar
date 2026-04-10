package handlers

import (
	"net/http"

	"domus-calendar/backend/internal/infrastructure/auth"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct{ jwt *auth.JWTManager }

func NewAuthHandler(jwt *auth.JWTManager) *AuthHandler { return &AuthHandler{jwt: jwt} }

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		UserID string `json:"userId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.UserID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}

	token, err := h.jwt.GenerateToken(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
