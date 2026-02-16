package routes

import (
	"net/http"
	"project/final/models"
	"project/final/utils"

	"github.com/gin-gonic/gin"
)

func signup(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request data",
		})
		return
	}
	var userFound *models.UserSign
	userFound, err = models.GetUserByEmail(user.Email)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get user by email",
		})
		return
	}
	if userFound != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "User already exists",
		})
		return
	}
	err = user.HashPassword()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to hash password",
		})
		return
	}

	newUser, err := models.SaveUser(&user)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to save user",
		})
		return
	}
	context.JSON(http.StatusCreated, newUser)
}

func login(context *gin.Context) {
	var user models.User
	err := context.ShouldBindJSON(&user)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request data",
		})
		return
	}
	var userFound *models.UserLogin
	userFound, err = models.GetUserLoginByEmail(user.Email)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get user by email",
		})
		return
	}
	if userFound == nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid credentials",
		})
		return
	}
	err = utils.ComparePassword(user.Password, userFound.Password)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid credentials",
		})
		return
	}
	token, err := utils.GenerateJWT(userFound.Email, userFound.ID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to generate token",
		})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
	})
}
