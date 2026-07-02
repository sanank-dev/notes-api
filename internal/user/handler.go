package user

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sanank-dev/notes-api/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	repo Repository
	jwt  *auth.JwtManger
}

func NewHandler(repo Repository, jwt *auth.JwtManger) *Handler {
	return &Handler{repo: repo, jwt: jwt}
}

type registerInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type loginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
type refreshInput struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}


func (h *Handler) Register(c *gin.Context) {
	var in registerInput

	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not process password"})
		return
	}
	id, err := h.repo.Create(c.Request.Context(), email, string(hash))
	if errors.Is(err, ErrEmailTaken) {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "email": email})
}

func (h *Handler) LogIn(c *gin.Context) {
	var in loginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	u, err := h.repo.GetByEmail(c.Request.Context(), email)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credential"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credential"})
		return
	}
	token, err := h.jwt.Generate(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue token"})
		return
	}

	// refresh token
	refresh, err := generateRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue token"})
		return
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	if err := h.repo.SaveRefreshToken(c.Request.Context(), u.ID, hashToken(refresh), expiresAt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not store token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User login sucessfully",
		"token":   token,
	})

}

func (h *Handler) Refresh(c *gin.Context) {
	var in refreshInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}

	userID, expiresAt,err := h.repo.GetRefreshToken(c.Request.Context(),hashToken(in.RefreshToken))
	if err != nil {
		c.JSON(http.StatusUnauthorized,gin.H{"error":"invalid refresh token "})
		return
	}
	if time.Now().After(expiresAt) {
			_ = h.repo.DeleteRefreshToken(c.Request.Context(), hashToken(in.RefreshToken))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token expired"})
			return
		}

	token ,err := h.jwt.Generate(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue token"})
				return
	
	}
	c.JSON(http.StatusOK,gin.H{"token":token})
}


func (h *Handler) Logout(c *gin.Context){
	var in refreshInput
	if err := c.ShouldBindJSON(&in);err != nil {
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}
	_ = h.repo.DeleteRefreshToken(c.Request.Context(),hashToken(in.RefreshToken))
	c.JSON(http.StatusOK,gin.H{"message":"logged out"})
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// hash it before storing / looking up
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
