package routes

import (
	"app/handlers"

	"github.com/gin-gonic/gin"
)

func RegisteredRoutes(r *gin.Engine) {

	r.GET("/health", handlers.GetHealth)
	r.POST("/upload", handlers.UploadFile)
	r.GET("/files", handlers.GetFiles)
	r.DELETE("/files/:id", handlers.DeleteFile)
	r.GET("/files/:id", handlers.DownloadFile)
}
