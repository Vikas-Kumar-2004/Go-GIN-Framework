package domains

import (
	"github.com/gin-gonic/gin"

	orgHttp "vendor-app/internal/organization/delivery/http"
)

// RegisterHR attaches employee and category routes to the parent API group.
func RegisterHR(
	api *gin.RouterGroup,
	employeeH *orgHttp.EmployeeHandler,
) {
	employees := api.Group("/admin/employees")
	{
		employees.GET("", employeeH.GetAll)
		employees.POST("", employeeH.Create)
		employees.GET("/:id", employeeH.GetByID)
		employees.PUT("/:id", employeeH.Update)
		employees.DELETE("/:id", employeeH.Delete)
	}

	
}
