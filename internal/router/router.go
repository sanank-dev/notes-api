package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sanank-dev/notes-api/internal/auth"
	"github.com/sanank-dev/notes-api/internal/notes"
	"github.com/sanank-dev/notes-api/internal/user"
)

func New(jwt *auth.JwtManger, userH *user.Handler, noteH *notes.Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()
	r.SetTrustedProxies(nil)

	r.POST("/register", userH.Register)
	r.POST("/login", userH.LogIn)
	r.POST("/refresh", userH.Refresh)
r.POST("/logout", userH.Logout)

	//protected
	notes := r.Group("/notes")
	notes.Use(auth.RequireAuth(jwt))
	{
		notes.POST("", noteH.Create)
		notes.GET("", noteH.List)
		notes.GET("/:id", noteH.GetByID)
		notes.PUT("/:id", noteH.Update)
		notes.DELETE("/:id", noteH.Delete)
	}
	return r
}
