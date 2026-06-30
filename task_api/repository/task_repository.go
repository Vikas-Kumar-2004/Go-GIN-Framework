package repository

import (
	"task_api/config"
	"task_api/models"
)

func CreateTask(task *models.Task) error {
	return config.DB.Create(&task).Error
}

func GetTask(userID uint) ([]models.Task, error) {
	var tasks []models.Task
	err := config.DB.Where("user_id=?", userID).Find(&tasks).Error // Find: Gets multiple records (list)
	return tasks, err

}

