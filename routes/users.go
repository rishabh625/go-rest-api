package routes

import (
	"fmt"
	"net/http"

	"example.com/rest-api/models"
	"example.com/rest-api/utils"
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
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to login User Bad Request", "error": err})
		return
	}
	id, err := user.ValidateCredentials()
	user.Id = id
	fmt.Println(err)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Failed to login User", "error": err.Error()})
		return
	}
	token, err := utils.CreateToken(user.Email, user.Id)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "Failed to login User"})
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "User login Sucessful", "token": token})
}
