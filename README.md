# User Management Service

A Go-based user management microservice using Gin, GORM, Cobra, and golang-migrate. Follows Clean Architecture principles.

---

## 🚀 Getting Started

### Clone the Repository

```bash
psql -U perma -d postgres 
password 111213
git clone https://github.com/your-username/user-management.git
cd user-management
```

### Set Up Environment Variables
Copy the .env.example file to .env and adjust the environment variables:
```bash
cp .env.example .env
```
### Install Dependencies
Run __go mod tidy__ to install the necessary dependencies:
```bash
go mod tidy
```

### Run Database Migrations
Before running the service, make sure your database is set up and migrations are applied. You can do this by running the migration command:
```bash
go run main.go migrate --fresh
```
This will reset the database and apply the latest migrations.

### Command
```bash
go run main.go migrate --up - Apply pending migrations

go run main.go migrate --down - Rollback the last migration

go run main.go migrate --fresh - Reset the database and apply migrations from scratch
```

### Run the Application
Start the application using:
```bash
go run main.go
```
The server will start on localhost:8080.

### Testing
Run tests with:
```bash
go test ./...
```

### Project Structure

```bash
user-management/
├── cmd/                     # Application entry point and commands
│   └── migrate/             # Migration command and logic
│       └── migrate.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── controllers/
│   │   ├── auth.go
│   │   ├── user.go
│   │   ├── role.go
│   │   └── permission.go      # New permission controller
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── rbac.go
│   │   └── permission.go      # New permission middleware
│   ├── models/
│   │   ├── user.go
│   │   ├── role.go
│   │   ├── permission.go
│   │   ├── user_role.go       # User-Role join table
│   │   └── role_permission.go # Role-Permission join table
│   ├── repositories/
│   │   ├── user_repo.go
│   │   ├── role_repo.go
│   │   ├── auth_repo.go
│   │   └── permission_repo.go # New permission repository
│   ├── services/
│   │   ├── auth_service.go
│   │   ├── user_service.go
│   │   ├── role_service.go
│   │   └── permission_service.go # New permission service
│   ├── utils/
│   │   ├── jwt.go
│   │   ├── response.go
│   │   └── validator.go
│   └── routes/
│       └── routes.go
├── migrations/              # SQL migration files
│   └── 001_create_users_table.up.sql
│   └── 001_create_users_table.down.sql
├── pkg/
│   ├── database/
│   │   └── database.go
│   └── logger/
│       └── logger.go
├── api/
│   └── docs/
├── .env.example             # Example environment file
├── go.mod                   # Go module dependencies
├── go.sum                   # Go module checksum
└── main.go    
```


### License
This project is licensed under the MIT License - see the LICENSE file for details.
```bash

This should cover the structure along with a description of the folders. Let me know if you need any further modifications!

```