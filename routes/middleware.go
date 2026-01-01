package routes

import (
	"net/http"

	"example.com/rest-api/utils"
	"github.com/gin-gonic/gin"
)

func Authenticate(ctx *gin.Context) {
	token := ctx.Request.Header.Get("Authorization")
	if token == "" {
		ctx.AbortWithStatus(http.StatusUnauthorized)
	}
	id, err := utils.VerifyToken(token)
	if err != nil {
		ctx.AbortWithStatus(http.StatusUnauthorized)
	}
	ctx.Set("user_id", id)
	ctx.Next()
}
