package handler

import (
	"net/http"
	"prometheus/service"
	"prometheus/types"

	"github.com/gin-gonic/gin"
)

func createUser(c *gin.Context) {
	var user types.User

	c.BindJSON(&user)

	err := service.CreateUser(c.Request.Context(), user)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}

	c.JSON(200, gin.H{
		"message": "added successfulle",
	})
}

func getUser(c *gin.Context) {

	users, err := service.GetUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}

	c.JSON(200, gin.H{
		"message": "fetch successfulle",
		"data":    users,
	})

}

// var CpuTemp = prometheus.NewGauge(prometheus.GaugeOpts{
// 	Name: "cpu_temperature_celsius",
// 	Help: "Current temperature of the CPU.",
// })

// func init() {
// 	prometheus.MustRegister(CpuTemp)
// }

// func metrix() gin.HandlerFunc {
// 	h := promhttp.Handler()

// 	return func(ctx *gin.Context) {
// 		h.ServeHTTP(ctx.Writer, ctx.Request)
// 	}
// }
