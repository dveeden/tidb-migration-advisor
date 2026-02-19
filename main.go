package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

const sep = "----------------------------------------------------------------"

func main() {
	query := flag.String("query", "", "query string")
	dsn := flag.String("dsn", "", "MySQL datasource name")
	file := flag.String("file", "", "MySQL datasource name")
	format := flag.String("format", "json", "output format: json or text")
	errorOnly := flag.Bool("error-only", false, "only show reports with errors (only for lists of text reports)")
	showDetail := flag.Bool("show-parsing-info", false, "show query parsing details, like AST")
	flag.Parse()
	if *format != "json" && *format != "text" {
		fmt.Fprintln(os.Stderr, "invalid format")
		os.Exit(1)
	}
	if (*query != "" && *dsn != "") || // Only one of query,dsn and file can be set.
		(*query != "" && *file != "") ||
		(*dsn != "" && *file != "") ||
		(*query == "" && *dsn == "" && *file == "") { // Setting neither is also invalid
		fmt.Fprintf(os.Stderr, "Usage for %s:\n", os.Args[0])
		flag.PrintDefaults()
		os.Exit(1)
	}

	if *query != "" {
		qr := testQuery(*query, *showDetail)
		if *format == "json" {
			qrj, _ := json.MarshalIndent(qr, "", "  ")
			fmt.Printf("Query Compatibility Report:\n%s\n", qrj)
		} else {
			fmt.Printf("Query Compatibility Report:\n%s\n%s\n", sep, qr)
		}
	}
	if *dsn != "" {
		// SHOW CREATE TABLE for all user tables
		qrs, err := testServer(*dsn, *showDetail)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s\n", err)
			os.Exit(1)
		}
		reportOutput(qrs, "Table Compatibility Report", *format, *errorOnly)

		// processlist queries
		qrs, err = testProcesslist(*dsn, *showDetail)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s\n", err)
			os.Exit(1)
		}
		reportOutput(qrs, "Processlist Query Compatibility Report", *format, *errorOnly)

		// general log and slow log queries
		qrs, err = testLogTable(*dsn, *showDetail)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s\n", err)
			os.Exit(1)
		}
		reportOutput(qrs, "Performance Schema, general/slow log Query Compatibility Report", *format, *errorOnly)
	}
	if *file != "" {
		fh, err := os.Open(*file)
		if err != nil {
			panic(err)
		}
		defer fh.Close()

		reader := bufio.NewReader(fh)

		var qrs []Report
		for {
			part, err := reader.ReadString(';')
			if err != nil {
				break
			}

			query := part[:len(part)-1]
			qr := testQuery(query, *showDetail)
			qrs = append(qrs, qr)
		}
		reportOutput(qrs, "File Query Compatibility Report", *format, *errorOnly)
	}
}

func reportOutput(qrs []Report, name string, format string, errorOnly bool) {

	if format == "json" {
		qrsj, _ := json.MarshalIndent(qrs, "", "  ")
		fmt.Printf("%s:\n%s\n", name, qrsj)
	} else {
		fmt.Printf("\033[1m%s\033[0m:\n", name)
		var totalerr int
		for _, qr := range qrs {
			if qr.HasError() {
				totalerr++
			}
			if errorOnly && !qr.HasError() {
				continue
			}
			fmt.Println(sep)
			fmt.Println(qr)
		}
		fmt.Println(sep)
		fmt.Printf("Summary: %d queries and %d errors.\n", len(qrs), totalerr)
		fmt.Println(sep)
	}
}
