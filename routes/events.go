package routes

import (
	"net/http"
	"project/final/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getEvents(c *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get events",
		})
		return
	}
	c.JSON(http.StatusOK, events)
}
func createEvent(context *gin.Context) {

	var event models.Event
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request data",
		})
		return
	}
	userId := context.GetInt64("userId")
	event.UserID = userId
	newEvent, err := models.EventSave(&event)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to save event",
		})
		return
	}
	context.JSON(http.StatusCreated, newEvent)
}

func getEventById(context *gin.Context) {
	eventId := context.Param("id")

	id, err := strconv.ParseInt(eventId, 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Event id must be an integer",
		})
		return
	}

	event, err := models.GetEventById(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get event by id",
			"details": err.Error(),
		})
		return
	}
	context.JSON(http.StatusOK, event)
}

func updateEvent(context *gin.Context) {
	eventId := context.Param("id")

	id, err := strconv.ParseInt(eventId, 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Event id must be an integer",
		})
		return
	}

	event, err := models.GetEventById(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get event by id",
			"details": err.Error(),
		})
		return
	}

	var updatedEvent models.Event
	err = context.ShouldBindJSON(&updatedEvent)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request data",
		})
		return
	}

	err = event.Modify(updatedEvent)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to modify event",
		})
		return
	}
	userId := context.GetInt64("userId")
	if !event.IsOwner(userId) {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}
	event, err = models.UpdateNewEvent(*event)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to update event",
		})
		return
	}
	context.JSON(http.StatusOK, event)
}

func deleteEvent(context *gin.Context) {
	eventId := context.Param("id")

	id, err := strconv.ParseInt(eventId, 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Event id must be an integer",
		})
		return
	}

	event, err := models.GetEventById(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to get event by id",
			"details": err.Error(),
		})
		return
	}
	userId := context.GetInt64("userId")
	if !event.IsOwner(userId) {
		context.JSON(http.StatusUnauthorized, gin.H{
			"message": "Unauthorized",
		})
		return
	}

	err = models.DeleteEvent(*event)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to delete event",
		})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"message": "Event deleted successfully",
	})
}
