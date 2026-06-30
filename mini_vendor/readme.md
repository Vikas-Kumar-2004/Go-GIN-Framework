1. Layer-Based Structure (Horizontal Slicing)
internal/
├── handlers/
│   ├── user_handler.go
│   ├── order_handler.go
│
├── services/
│   ├── user_service.go
│   ├── order_service.go
│
├── repositories/
│   ├── user_repo.go
│   ├── order_repo.go
│
├── models/
│   ├── user.go
│   ├── order.go

Called:
Layered Architecture
N-Tier Architecture
Traditional MVC-style backend

Pros ✅ Easy to understand for beginners

Cons ❌ As project grows, files become scattered

For example, changing Order functionality requires visiting:

handlers/order_handler.go
services/order_service.go
repositories/order_repo.go
models/order.go