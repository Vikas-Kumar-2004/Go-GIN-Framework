package handlers

import (
	"multi-tenant/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminDashboard(c *gin.Context) {
	claims := c.MustGet("claims").(*models.JwtCustomClaims)
	if claims.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin can access it only"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":     "Welcome to Admin Dashboard",
		"employee_id": claims.EmployeeID,
	})
}

func TenantDashboard(c *gin.Context) {
	claims := c.MustGet("claims").(*models.JwtCustomClaims)
	if claims.Role != "tenant" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tenant can access it only"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":     "Welcome to Tenant Dashboard",
		"employee_id": claims.EmployeeID,
	})
}

func EmployeeDashboard(c *gin.Context) {
	claims := c.MustGet("claims").(*models.JwtCustomClaims)
	if claims.Role != "employee" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Employee can access it only"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":     "Welcome to Employee Dashboard",
		"employee_id": claims.EmployeeID,
	})
}
