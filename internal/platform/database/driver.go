// Package database owns database runtime and transaction infrastructure.
package database

import _ "modernc.org/sqlite"

// DriverName is the database/sql name registered by modernc.org/sqlite.
const DriverName = "sqlite"
