package main

import (
	"net/http"

	"example.com/rest-api/models"
	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()
	server.GET("/events", getEvents)
	server.POST("/events/save")
	server.Run(":8080")
}

func getEvents(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, models.GetAllEvents)
}

func saveEvents(ctx *gin.Context) {
	var events models.Event
	ctx.BindJSON(events)
	models.Save(&events)
	ctx.JSON(http.StatusAccepted, gin.H{"message": "Recieved Message"})
}
