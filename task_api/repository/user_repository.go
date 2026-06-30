package repository

import (
	"task_api/config"
	"task_api/models"
)

func CreateUser(user *models.User) error {
	return config.DB.Create(user).Error
}

func GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := config.DB.Where("email=?", email).First(&user).Error // // First : Gets only one record 
	return &user, err

}
