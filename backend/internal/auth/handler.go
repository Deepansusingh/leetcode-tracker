package auth

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Deepansusingh/leetcode-tracker/internal/config"
)

type Handler struct {
	repo *Repository
	cfg  *config.Config
}

func NewHandler(
	repo *Repository,
	cfg *config.Config,
) *Handler {
	return &Handler{
		repo: repo,
		cfg:  cfg,
	}
}

func (h *Handler) Register(c *gin.Context) {

	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "failed to hash password",
		})
		return
	}

	err = h.repo.CreateUser(
		context.Background(),
		req.Name,
		req.Email,
		hash,
	)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(201, gin.H{
		"message": "user created",
	})
}

func (h *Handler) Login(c *gin.Context) {

	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	user, err := h.repo.GetUserByEmail(
		context.Background(),
		req.Email,
	)

	if err != nil {
		c.JSON(401, gin.H{
			"error": "invalid credentials",
		})
		return
	}

	if !CheckPassword(
		req.Password,
		user.PasswordHash,
	) {
		c.JSON(401, gin.H{
			"error": "invalid credentials",
		})
		return
	}

	token, err := GenerateToken(
		user.ID,
		h.cfg.JWTSecret,
	)

	if err != nil {
		c.JSON(500, gin.H{
			"error": "failed to generate token",
		})
		return
	}

	c.JSON(200, gin.H{
		"token": token,
	})
}

func (h *Handler) Me(c *gin.Context) {

	userID := c.MustGet("userID").(string)

	user, err := h.repo.GetUserByID(
		context.Background(),
		userID,
	)

	if err != nil {
		c.JSON(404, gin.H{
			"error": "user not found",
		})
		return
	}

	c.JSON(200, gin.H{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}