module golangCheckAbonnement

go 1.26.8

// the datbase package
replace github.com/TheRe-Der/database v0.0.0 => ./database

require (
	github.com/TheRe-Der/database v0.0.0
	github.com/go-sql-driver/mysql v1.11.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
)
