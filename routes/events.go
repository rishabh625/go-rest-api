package routes

import (
	"fmt"
	"net/http"
	"strconv"

	"example.com/rest-api/models"
	"github.com/gin-gonic/gin"
)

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
	userIdString, _ := ctx.Get("user_id")
	fmt.Println("UID: ", userIdString)
	fmt.Println(ctx.Keys)
	events.UserId = userIdString.(int64)
	ev := events.Save()
	fmt.Println("Events : ", ev)
	ctx.JSON(http.StatusAccepted, gin.H{"message": "Recieved Message", "data": ev})
}

func updateEvents(ctx *gin.Context) {
	id := ctx.Param("id")
	eventId, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}
	var event models.Event
	err = ctx.BindJSON(&event)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}
	models.GetEvent(int64(eventId))
	event.Id = int64(eventId)
	userIdString, _ := ctx.Get("user_id")
	event.UserId = userIdString.(int64)
	err = event.UpdateEvent()
	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update", "error": err})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Updated Sucessfully"})

}

func deleteEvents(ctx *gin.Context) {
	id := ctx.Param("id")
	eventId, err := strconv.Atoi(id)
	if err != nil {
		fmt.Println(err)
		panic(err)
	}
	models.GetEvent(int64(eventId))
	var event models.Event
	event.Id = int64(eventId)
	err = event.DeleteEvent()
	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete", "error": err})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Deleted Sucessfully"})

}
