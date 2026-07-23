package db

import "database/sql"

// DB is the shared connection used by the models package.
var DB *sql.DB
