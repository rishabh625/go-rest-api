package routes

import (
	"net/http"

	"example.com/rest-api/models"
	"github.com/gin-gonic/gin"
)

func saveUser(ctx *gin.Context) {
	var user models.User
	err := ctx.ShouldBindJSON(&user)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to save User", "error": err})
		return
	}
	err = user.Save()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to save User", "error": err})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "User Saved Sucessfully"})
}

func login(ctx *gin.Context) {
	var user models.User
	err := ctx.ShouldBindJSON(&user)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to login User", "error": err})
		return
	}
	err = user.ValidateCredentials()
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to login User", "error": err})
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "User login Sucessfully"})
}
