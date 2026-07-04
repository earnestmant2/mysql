package mysql

import (
	"database/sql/driver"
	"errors"
)

// mysqlConn is a MySQL connection.
type mysqlConn struct {
	id     uint64
	dsn    string
	session *mysqlSession
	tx     *mysqlTx
}

// isInTransaction checks if the connection is in a transaction.
func (c *mysqlConn) isInTransaction() bool {
	return c.tx != nil
}

// isDirty checks if the connection has written data.
func (c *mysqlConn) isDirty() bool {
	// Check if the connection has written data.
	// ...
	return false
}

// markBad marks the connection as bad.
func (c *mysqlConn) markBad() {
	// Mark the connection as bad.
	// ...
}

// isValid checks if the connection is still valid.
func (c *mysqlConn) isValid() bool {
	// Check if the connection is still alive.
	// ...
	return true
}

// CheckBadConn checks if the connection is bad.
func (c *mysqlConn) CheckBadConn(err error) bool {
	// Check if the connection is bad.
	if errors.Is(err, driver.ErrBadConn) {
		// Check if it's safe to retry.
		if !c.isInTransaction() && !c.isDirty() {
			return true
		}
	}
	return false
}
