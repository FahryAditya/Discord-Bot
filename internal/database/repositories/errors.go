package repositories

import "errors"

// ErrDatabaseUnavailable is returned when a repository method is called without an active DB connection.
var ErrDatabaseUnavailable = errors.New("database is not configured (set DATABASE_URL)")
