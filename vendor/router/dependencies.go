package route

import (
	"github.com/jackc/pgx/v5/pgxpool"

	orgHttp "vendor-app/internal/organization/delivery/http"

	orgPostgres "vendor-app/internal/organization/repository/postgres"

	orgService "vendor-app/internal/organization/service"

	
)

// Handlers stores all HTTP handlers used by routes.
// This helps keep route registration clean and organized.
type Handlers struct {
	Employee *orgHttp.EmployeeHandler
}

// BuildHandlers creates and connects all dependencies.
//
// Flow:
//
// Database Pool
//
//	↓
//
// Repository  -> handles DB queries
//
//	↓
//
// Service     -> contains business logic
//
//	↓
//
// Handler     -> handles HTTP requests/responses
//
// This pattern follows Clean Architecture / Layered Architecture.
func BuildHandlers(db *pgxpool.Pool) *Handlers {

	// Create repository with database connection
	employeeRepo := orgPostgres.NewEmployeeRepository(db)

	// Inject repository into service layer
	employeeService := orgService.NewEmployeeService(employeeRepo)

	// Inject service into HTTP handler
	employeeH := orgHttp.NewEmployeeHandler(employeeService)

	

	// Return all handlers
	return &Handlers{
		Employee: employeeH,
	
	}
}
