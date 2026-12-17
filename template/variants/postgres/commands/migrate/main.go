package main

import (
	hexsql "github.com/king-glitch/hexag/framework/sql"

	postgresadapter "{{MODULE_PATH}}/internal/adapters/database/postgres"
)

func main() {
	hexsql.MigratePostgres[postgresadapter.DB]()
}
