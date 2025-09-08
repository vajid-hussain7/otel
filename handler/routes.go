package handler

import (
	"github.com/gin-gonic/gin"
)

func InitRoutes(router *gin.Engine) {
	router.GET("/getusers", getUser)
	router.POST("/user", createUser)
	// router.GET("/metrics", metrix())
}
