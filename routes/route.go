package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)
	authGroup := server.Group("/")
	authGroup.Use(Authenticate)
	authGroup.GET("/events/:id", getEventByID)
	authGroup.POST("/events/save", saveEvents)
	authGroup.PUT("/events/:id", updateEvents)
	authGroup.DELETE("/events/:id", deleteEvents)
	server.POST("/user/signup", saveUser)
	server.POST("/login", login)
	authGroup.POST("/events/:id/register", registerEvent)
}
