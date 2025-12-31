package routes

import "github.com/gin-gonic/gin"

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEventByID)
	server.POST("/events/save", saveEvents)
	server.PUT("/events/:id", updateEvents)
	server.DELETE("/events/:id", deleteEvents)
	server.POST("/user/signup", saveUser)
	server.POST("/login", login)
	server.POST("/events/:id/register", registerEvent)
}
