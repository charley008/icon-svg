package app

import (
	"context"
	"database/sql/driver"
	"errors"
)

// ATTACH and connection pragmas disappear when database/sql retires a
// connection. Initialize every replacement before it enters the pool.
type runtimeConnector struct {
	drv                  driver.Driver
	catalog, runtimeFile string
}

func (c runtimeConnector) Driver() driver.Driver { return c.drv }
func (c runtimeConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.drv.Open(c.catalog)
	if err != nil {
		return nil, err
	}
	exec, ok := conn.(driver.ExecerContext)
	if !ok {
		conn.Close()
		return nil, errors.New("sqlite driver lacks ExecContext")
	}
	if _, err = exec.ExecContext(ctx, catalogPragmas, nil); err == nil {
		_, err = exec.ExecContext(ctx, "ATTACH DATABASE ? AS runtime", []driver.NamedValue{{Ordinal: 1, Value: c.runtimeFile}})
	}
	if err == nil {
		_, err = exec.ExecContext(ctx, "PRAGMA runtime.cache_size=-512", nil)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}
