module {{MODULE_PATH}}

go 1.27.1

require (
	github.com/gofiber/fiber/v3 v3.5.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/joho/godotenv v1.5.1
	github.com/king-glitch/hexag v0.0.47
	github.com/pkg/errors v0.9.1
	github.com/rs/zerolog v1.35.1
	github.com/skudra-go/ant v0.8.0
)

replace github.com/king-glitch/hexag => {{HEXAG_PATH}}
