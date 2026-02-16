package middlewares

import (
	"net/http"
	"project/final/utils"

	"github.com/gin-gonic/gin"
)

func Authenticate(context *gin.Context) {
	tokenString := context.GetHeader("Authorization")
	if tokenString == "" {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}
	parsedToken, err := utils.VerifyJWT(tokenString)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}
	userId, err := utils.GetUserIdFromJWT(parsedToken)
	if err != nil {
		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}
	context.Set("userId", userId)
	context.Next()
}
