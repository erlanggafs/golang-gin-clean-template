## Directory structure
/cmd              // Entry point
/internal          // Internal Workflow
  /entity          // Bussiness domain model
  /usecase         // Interface & Main Bussiness Logic
  /repository      // Interface (Abstraction) of data layer
  /infrastructure  // Implementation of data layer Interface
  /delivery        // Handler of usecase
/pkg               // Helper & Utility
/migrations        // Database migration

## dependency
gin      → `go get github.com/gin-gonic/gin`
pq       → `go get github.com/lib/pq`
godotenv → `go get github.com/joho/godotenv`
sqlx     → `go get github.com/jmoiron/sqlx`

## Database
golang-migrate → Create & Execute migration (migration tool)

to install ` go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`

run migrate database `$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/clean_go?sslmode=disable`

`migrate -verbose -source "file://C:/Users/004/Documents/Backend/clean-go/migrations" -database "$env:DATABASE_URL" up`