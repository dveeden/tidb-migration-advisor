package main

func testLogTable(dsn string, showDetail bool) (qrs []Report, err error) {
	var query string

	// Slow query log
	//
	// SET GLOBAL slow_query_log = 1;
	// SET GLOBAL long_query_time = 0;
	// SET GLOBAL log_output = 'TABLE';
	rows, err := db.Query(
		`SELECT DISTINCT sql_text FROM mysql.slow_log`,
	)
	for rows.Next() {
		err = rows.Scan(&query)
		if err != nil {
			return
		}
		qr := testQuery(query, showDetail)
		qr.Query = query
		qrs = append(qrs, qr)
	}
	rows.Close()

	// General query log
	//
	// SET GLOBAL general_log = 1;
	// SET GLOBAL log_output = 'TABLE';
	//
	// Note: this can contain queries with invalid syntax.
	rows, err = db.Query(
		`SELECT DISTINCT argument FROM mysql.general_log WHERE command_type='Query'`,
	)
	for rows.Next() {
		err = rows.Scan(&query)
		if err != nil {
			return
		}
		qr := testQuery(query, showDetail)
		qr.Query = query
		qrs = append(qrs, qr)
	}
	rows.Close()

	// Performance Schema
	//
	rows, err = db.Query(
		`SELECT DISTINCT SQL_TEXT FROM performance_schema.events_statements_history WHERE SQL_TEXT IS NOT NULL`,
	)
	for rows.Next() {
		err = rows.Scan(&query)
		if err != nil {
			return
		}
		qr := testQuery(query, showDetail)
		qr.Query = query
		qrs = append(qrs, qr)
	}
	rows.Close()

	return
}
