package notes

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sanank-dev/notes-api/internal/auth"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

type noteInput struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}

func (h *Handler) Create(c *gin.Context) {
	var userId = auth.UserID(c)
	var in noteInput

	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	n, err := h.repo.Create(c.Request.Context(), userId, in.Title, in.Title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, n)
}

func (h *Handler) GetByID(c *gin.Context) {
	userId := auth.UserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	n, err := h.repo.GetByID(c.Request.Context(), userId, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": ErrNotFound})
		return
	}
	c.JSON(http.StatusOK, n)
}

func (h *Handler) List(c *gin.Context) {
	userId := auth.UserID(c)

	notes, err := h.repo.List(c.Request.Context(), userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, notes)
}

func (h *Handler) Update(c *gin.Context) {
	userId := auth.UserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var in noteInput
	if err := c.ShouldBindJSON(&in);err != nil {
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}
	note ,err := h.repo.Update(c.Request.Context(),userId,id,in.Title,in.Content)
	if err != nil {
		c.JSON(http.StatusNotFound,gin.H{"error":"note not found"})
		return
	}
	if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update note"})
			return
		}
		c.JSON(http.StatusOK, note)

}

func (h *Handler) Delete(c *gin.Context) {
	userId := auth.UserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	err = h.repo.Delete(c, userId, id)
	if err != nil {

		if errors.Is(err, ErrNotFound) {

			c.JSON(http.StatusNotFound, gin.H{"error": ErrNotFound})
			return
		}
		c.JSON(http.StatusOK, gin.H{"error": "could not delte note"})
	}
	c.JSON(http.StatusOK, gin.H{"message": "Note Sucessfully Deleted"})

}
