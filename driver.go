package mysql

import (
	"database/sql/driver"
)

// MySQLDriver is the MySQL driver.
type MySQLDriver struct{}

// Open returns a new MySQL connection.
func (d *MySQLDriver) Open(dsn string) (driver.Conn, error) {
	return newConn(dsn)
}

// CheckNamedValue implements the driver.NamedValueChecker interface.
func (d *MySQLDriver) CheckNamedValue(nv *driver.NamedValue) error {
	return nil
}
