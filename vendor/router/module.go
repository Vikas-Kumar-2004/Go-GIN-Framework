package route

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)


// Init is the main entry point for routing.
//
// main.go calls this function to:
// 1. Build all application handlers
// 2. Create the Gin engine
// 3. Register all routes
//
// This keeps main.go very clean.
func Init(db *pgxpool.Pool) *gin.Engine {

	// Build all handlers with dependencies injected
	h := ProvideHandlers(db)

	// Create and return configured Gin router
	return ProvideEngine(h, db)
}


// ProvideHandlers creates all module handlers.
//
// Why separate this?
// ------------------
// When the project grows, you may have:
//
// UserHandler
// ProductHandler
// AuthHandler
// OrderHandler
//
// All handler initialization stays in ONE place.
//
// This improves:
// - maintainability
// - scalability
// - readability
func ProvideHandlers(db *pgxpool.Pool) *Handlers {

	// Calls BuildHandlers which wires:
	// repository -> service -> handler
	return BuildHandlers(db)
}


// ProvideEngine creates the Gin engine
// and injects ready-to-use handlers into routes.
//
// Why use this?
// -------------
// Keeps router creation separate from dependency creation.
//
// Responsibilities:
// - setup middleware
// - setup routes
// - inject handlers
// - configure server behavior
//
// This separation follows Clean Architecture principles.
func ProvideEngine(h *Handlers, db *pgxpool.Pool) *gin.Engine {

	// Calls New() where:
	// - gin.Default() is created
	// - routes are registered
	// - middleware is added
	return New(db, h)
}