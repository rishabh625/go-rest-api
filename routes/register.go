package routes

import (
	"net/http"
	"strconv"

	"example.com/rest-api/models"
	"github.com/gin-gonic/gin"
)

func registerEvent(ctx *gin.Context) {
	userId := ctx.GetInt64("user_id")
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Could Not find Event"})
		return
	}
	e := models.GetEvent(int64(id))
	registeredId, err := e.RegisterEvent(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could Not Register for Event"})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "Registered for Event Successfully", "id": registeredId})
}

func cancelRegisterEvent(ctx *gin.Context) {
	userId := ctx.GetInt64("user_id")
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Could Not find Event"})
		return
	}
	e := models.GetEvent(int64(id))
	registeredId, err := e.RegisterEvent(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Could Not Register for Event"})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "Registered for Event Successfully", "id": registeredId})
}
