package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter initializes the Gin router.
// Ginルーターを初期化します。
func NewRouter() *gin.Engine {
	router := gin.Default()

	// サンプルのエンドポイント
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	return router
}
