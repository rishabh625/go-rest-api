package main

import (
	"fmt"
	"net/http"
	"strconv"

	"example.com/rest-api/db"
	"example.com/rest-api/models"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEventByID)
	server.POST("/events/save", saveEvents)
	server.Run(":8080")
}

func getEventByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		panic(err)
	}
	e := models.GetEvent(int64(id))
	ctx.JSON(http.StatusOK, e)
}

func getEvents(ctx *gin.Context) {
	ev := models.GetAllEvents()
	if len(ctx.Errors.Errors()) > 0 {
		fmt.Println("Got Error : ", ctx.Errors.Errors())
	}
	ctx.JSON(http.StatusOK, ev)
}

func saveEvents(ctx *gin.Context) {
	fmt.Println("In save")
	var events models.Event
	err := ctx.BindJSON(&events)
	if err != nil {
		fmt.Println("Got error ", err)
		return
	}
	ev := events.Save()
	fmt.Println("Events : ", ev)
	ctx.JSON(http.StatusAccepted, gin.H{"message": "Recieved Message", "data": ev})
}
