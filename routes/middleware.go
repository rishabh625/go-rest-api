package routes

import (
	"fmt"
	"net/http"

	"example.com/rest-api/utils"
	"github.com/gin-gonic/gin"
)

func Authenticate(ctx *gin.Context) {
	token := ctx.Request.Header.Get("Authorization")
	fmt.Println("token : ", token)
	if token == "" {
		ctx.AbortWithStatus(http.StatusUnauthorized)
	}
	id, err := utils.VerifyToken(token)
	if err != nil || id == 0 {
		fmt.Println(err)
		ctx.AbortWithStatus(http.StatusUnauthorized)
	}
	ctx.Set("user_id", id)
	ctx.Next()
}
