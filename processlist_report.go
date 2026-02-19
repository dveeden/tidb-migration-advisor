package main

func testProcesslist(dsn string, showDetail bool) (qrs []Report, err error) {
	var query string
	rows, err := db.Query(
		`SELECT info FROM information_schema.processlist
		WHERE command='Query' AND ID<>CONNECTION_ID()`,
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
	return
}
