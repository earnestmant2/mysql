package mysql

import (
	"database/sql/driver"
)

// mysqlSession represents a MySQL session.
type mysqlSession struct {
	systemVars map[string]string
	collation  string
}

// applySystemVars applies the system variables to the session.
func (s *mysqlSession) applySystemVars() error {
	// Apply the system variables to the session.
	for key, value := range s.systemVars {
		// Set the system variable.
		// ...
	}
	return nil
}

// reset resets the session.
func (s *mysqlSession) reset() error {
	// Reset the session variables.
	s.systemVars = make(map[string]string)
	s.collation = ""
	return nil
}

// reinit reinitializes the session.
func (c *mysqlConn) reinit() error {
	// Reinitialize the session variables.
	if err := c.session.applySystemVars(); err != nil {
		return err
	}
	return nil
}
