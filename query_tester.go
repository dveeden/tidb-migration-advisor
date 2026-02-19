package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/pingcap/tidb/pkg/parser"
	"github.com/pingcap/tidb/pkg/parser/ast"
	"github.com/pingcap/tidb/pkg/parser/format"
	_ "github.com/pingcap/tidb/pkg/parser/test_driver"
)

var p = parser.New()

func testQuery(query string, showDetail bool) (qr Report) {
	qr.Query = query
	stmtNodes, _, err := p.ParseSQL(query)
	if err != nil {
		qr.ParserError = err.Error()
		return
	}

	qt := &queryTester{
		showDetail: showDetail,
	}
	stmtNodes[0].Accept(qt)
	qr.CheckerErrors = qt.errors
	qr.RestoredQuery = qt.restored
	qr.Advise = qt.advise

	if s, ok := stmtNodes[0].(*ast.SelectStmt); ok {
		if s.Kind == ast.SelectStmtKindValues {
			qr.CheckerErrors = append(qr.CheckerErrors, "VALUES statement is not supported")
			qr.Advise = append(qr.Advise, "See https://github.com/pingcap/tidb/issues/21486")
		}

		if s.LockInfo != nil && s.LockInfo.LockType == ast.SelectLockForUpdateSkipLocked {
			qr.CheckerErrors = append(qr.CheckerErrors, "FOR UPDATE SKIP LOCKED is not supported")
			qr.Advise = append(qr.Advise, "See https://github.com/pingcap/tidb/issues/18207")
		}
	}

	if s, ok := stmtNodes[0].(*ast.ShowStmt); ok {
		if s.Tp == ast.ShowReplicaStatus {
			qr.CheckerErrors = append(qr.CheckerErrors, "SHOW REPLICA STATUS is not supported")
		}
	}

	if _, ok := stmtNodes[0].(*ast.OptimizeTableStmt); ok {
		qr.CheckerErrors = append(qr.CheckerErrors, "OPTIMIZE TABLES is not supported")
	}

	if s, ok := stmtNodes[0].(*ast.CreateTableStmt); ok {
		if s.Select != nil {
			qr.CheckerErrors = append(qr.CheckerErrors, "CREATE TABLE...SELECT is not supported")
		}
	}

	return
}

type queryTester struct {
	level      int
	errors     []string
	restored   string
	showDetail bool
	advise     []string
}

func (v *queryTester) Enter(in ast.Node) (ast.Node, bool) {
	// fmt.Printf("DETAIL: %#v\n", in)
	var b bytes.Buffer
	rctx := format.NewRestoreCtx(format.DefaultRestoreFlags|format.RestoreTiDBSpecialComment, &b)

	in.Restore(rctx)
	if v.restored == "" {
		v.restored = string(b.Bytes())
	}
	if v.showDetail {
		fmt.Printf("%s→ %T (%s)\n", strings.Repeat(" ", v.level), in, string(b.Bytes()))
		v.level++
	}

	if _, ok := in.(*ast.CallStmt); ok {
		v.errors = append(v.errors, "CALL is not suported")
		v.advise = append(v.advise, "Use microservices instead of stored procedures.")
	}

	if fn, ok := in.(*ast.FuncCallExpr); ok {
		if !slices.Contains(builtins, fn.FnName.L) {
			v.errors = append(v.errors, fmt.Sprintf("unknown SQL function: %s", fn.FnName))
		}
	}

	if ips, ok := in.(*ast.IndexPartSpecification); ok {
		if ips.Desc == true {
			v.errors = append(v.errors, "descending index is not supported")
			v.advise = append(v.advise, "See https://github.com/pingcap/tidb/issues/2519")
		}
	}

	return in, false
}

func (v *queryTester) Leave(in ast.Node) (ast.Node, bool) {
	if v.showDetail {
		v.level--
	}
	return in, true
}
