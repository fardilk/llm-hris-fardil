package db

import (
	"database/sql"
	"log"
	"time"
)

// ExecWithLog wraps DB.Exec and logs the SQL, args and duration.
func ExecWithLog(query string, args ...interface{}) (sql.Result, error) {
	start := time.Now()
	res, err := DB.Exec(query, args...)
	dur := time.Since(start)
	if err != nil {
		log.Printf("[SQL EXEC] ERR dur=%s query=%q args=%v err=%v", dur, query, args, err)
	} else {
		log.Printf("[SQL EXEC] OK  dur=%s query=%q args=%v", dur, query, args)
	}
	return res, err
}

// QueryWithLog wraps DB.Query and logs the SQL, args and duration.
func QueryWithLog(query string, args ...interface{}) (*sql.Rows, error) {
	start := time.Now()
	rows, err := DB.Query(query, args...)
	dur := time.Since(start)
	if err != nil {
		log.Printf("[SQL QUERY] ERR dur=%s query=%q args=%v err=%v", dur, query, args, err)
	} else {
		log.Printf("[SQL QUERY] OK  dur=%s query=%q args=%v", dur, query, args)
	}
	return rows, err
}

// QueryRowWithLog logs the SQL and args, then performs DB.QueryRow.
// Note: database/sql only returns errors from QueryRow during Scan(),
// so we cannot time the execution precisely here.
func QueryRowWithLog(query string, args ...interface{}) *sql.Row {
	log.Printf("[SQL ROW] query=%q args=%v", query, args)
	return DB.QueryRow(query, args...)
}
