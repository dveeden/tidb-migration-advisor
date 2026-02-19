package main

import (
	"fmt"
	"strings"
)

type Report struct {
	Query         string   `json:"query"`
	Table         Table    `json:"table"`
	RestoredQuery string   `json:"query_restored"`
	ParserError   string   `json:"parser_error"`
	CheckerErrors []string `json:"checker_errors"`
	Advise        []string `json:"advise"`
}

func (r *Report) HasError() bool {
	return r.ParserError != "" || len(r.CheckerErrors) > 0
}

func (r Report) String() (output string) {
	if r.Query != "" {
		if strings.Contains(r.Query, "\n") {
			output += fmt.Sprintf("Query:\n%s\n\n", r.Query)
		} else {
			output += fmt.Sprintf("Query: %s\n", r.Query)
		}
	}
	if r.Table.Table != "" {
		output += fmt.Sprintf("Table: %s.%s\n", r.Table.Schema, r.Table.Table)
	}
	if r.ParserError != "" {
		output += fmt.Sprintf("\u274c Parser error: %s\n", r.ParserError)
	}
	for i, ce := range r.CheckerErrors {
		output += fmt.Sprintf("\u274c Check error %d: %s\n", i, ce)
	}
	if len(r.Advise) > 0 {
		output += fmt.Sprintln("Advise:")
		for _, a := range r.Advise {
			output += fmt.Sprintf("- %s\n", a)
		}
	}
	return
}
