package route

import (
	"vendor-app/router/domains"

	
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New creates the Gin engine and registers all route groups.
func New(db *pgxpool.Pool, h *Handlers) *gin.Engine {
	r := gin.Default()
	domains.RegisterHR(r.Group(""), h.Employee)
	return r
}
