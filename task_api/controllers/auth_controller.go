package controllers

import (
	"net/http"
	"task_api/models"
	"task_api/repository"
	"task_api/utils"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var user models.User

	if err := c.BindJSON(&user); err != nil {
		utils.Error(c, "Invalid Token", 400)
		return
	}
	err := repository.CreateUser(&user)
	if err != nil {
		utils.Error(c, err.Error(), 500)
		return
	}

	utils.Success(c, user)

}

func Login(c *gin.Context) {
	var input models.User
	c.BindJSON(&input)
	user, err := repository.GetUserByEmail(input.Email)
	if err != nil {
		utils.Error(c, "User not found", http.StatusNotFound)
		return
	}
	if user.Password != input.Password {
		utils.Error(c, "Invalid Credentials", 401)
		return
	}
	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		utils.Error(c, "Token error", 500)
		return
	}
	utils.Success(c, gin.H{
		"token": token,
	})

}
