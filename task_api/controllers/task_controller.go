package controllers

import (
	"task_api/models"
	"task_api/repository"
	"task_api/utils"

	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	var task models.Task

	c.BindJSON(&task)
	task.UserID = userID
	repository.CreateTask(&task)
	utils.Success(c, task)
}

func GetTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	tasks, _ := repository.GetTask(userID)
	utils.Success(c, tasks)
}
