package database

import (
	"database/sql"
	"errors"

	"github.com/XSAM/otelsql"
	"github.com/lib/pq"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"go.opentelemetry.io/otel/metric/noop"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

var logger = logging.GetLoggerInstance()

// GetDatabaseConnectionFor opens a new *sql.DB, which the caller has to close.
// When traced, every statement run with a context makes one client span, child
// of the span in that context, with the statement text and never its parameters.
func GetDatabaseConnectionFor(connectionString string, traced bool) (*sql.DB, error) {
	open := sql.Open
	if traced {
		open = openTraced
	}
	db, err := open("postgres", connectionString)
	if err != nil {
		logger.LogErrorFor(err)
	}
	return db, err
}

func openTraced(driverName, connectionString string) (*sql.DB, error) {
	return otelsql.Open(driverName, connectionString,
		otelsql.WithAttributes(semconv.DBSystemNamePostgreSQL),
		otelsql.WithSpanOptions(otelsql.SpanOptions{
			OmitConnectorConnect: true,
			OmitConnResetSession: true,
			OmitConnPrepare:      true,
			OmitRows:             true,
			RecordError:          isSafeToRecord,
		}),
		// Traces only: a handle is opened for each repository call.
		otelsql.WithMeterProvider(noop.NewMeterProvider()),
	)
}

// isSafeToRecord tells whether the message of err can go in a span. Postgres
// quotes the offending parameter in some messages, such as
// `invalid input syntax for type integer: "..."`, so only the classes of errors
// known not to do so are recorded. The span of any other Postgres error is not
// marked as failed; the error still reaches the caller.
func isSafeToRecord(err error) bool {
	var postgresError *pq.Error
	if !errors.As(err, &postgresError) {
		return true
	}
	switch postgresError.Code.Class() {
	case "08", // connection exception
		"23", // integrity constraint violation: the values are in Detail, which Error() leaves out
		"40", // transaction rollback
		"42", // syntax error or access rule violation
		"53", // insufficient resources
		"57": // operator intervention
		return true
	}
	return false
}

func CloseResources(rows *sql.Rows, query *sql.Stmt, db *sql.DB) {
	if rows != nil {
		defer rows.Close()
	}
	if query != nil {
		defer query.Close()
	}
	if db != nil {
		defer db.Close()
	}
}
