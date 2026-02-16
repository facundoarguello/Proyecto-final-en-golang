package routes

import (
	"net/http"
	"project/final/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func registerForEvent(context *gin.Context) {
	userId := context.GetInt64("userId")
	eventId := context.Param("id")
	eventIdInt, err := strconv.ParseInt(eventId, 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Event id must be an integer",
		})
		return
	}
	_, err = models.GetEventById(eventIdInt)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get event by id",
		})
		return
	}
	err = models.RegisterForEvent(eventIdInt, userId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to register for event",
		})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"message": "Registered for event successfully",
	})
}

func cancelRegistration(context *gin.Context) {
	userId := context.GetInt64("userId")
	eventId := context.Param("id")
	eventIdInt, err := strconv.ParseInt(eventId, 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Event id must be an integer",
		})
		return
	}
	_, err = models.GetEventById(eventIdInt)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get event by id",
		})
		return
	}
	err = models.CancelRegistration(eventIdInt, userId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to cancel registration",
		})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"message": "Cancelled registration successfully",
	})
}
