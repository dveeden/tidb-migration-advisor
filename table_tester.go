package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-mysql-org/go-mysql/driver"
)

var db *sql.DB

type Table struct {
	Schema string `json:"schema"`
	Table  string `json:"table"`
}

func testTable(t Table, showDetail bool) (qr Report, err error) {
	var stmt string
	var dummy any
	err = db.QueryRow(
		// This doesn't work with ? placeholders...
		fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`", t.Schema, t.Table),
	).Scan(&dummy, &stmt)
	if err != nil {
		return
	}
	qr = testQuery(stmt, showDetail)
	qr.Table = t
	return
}

func testServer(dsn string, showDetail bool) (qrs []Report, err error) {
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return
	}
	err = db.Ping()
	if err != nil {
		return
	}

	rows, err := db.Query(`SELECT TABLE_SCHEMA, TABLE_NAME FROM information_schema.TABLES
	WHERE TABLE_TYPE='BASE TABLE'
	AND TABLE_SCHEMA NOT IN ('sys','performance_schema','information_schema','mysql')`)
	if err != nil {
		return
	}
	var tables []Table
	for rows.Next() {
		var t Table
		err = rows.Scan(&t.Schema, &t.Table)
		if err != nil {
			return
		}
		tables = append(tables, t)
	}
	for _, t := range tables {
		var qr Report
		qr, err = testTable(t, showDetail)
		if err != nil {
			return
		}
		qrs = append(qrs, qr)
	}
	return
}
