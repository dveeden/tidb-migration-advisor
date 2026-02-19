package main

import "testing"

func TestTestQuery(t *testing.T) {
	testcases := []struct {
		query string
		err   bool
	}{
		// These should pass
		{`SELECT 1`, false},
		{`SELECT UUID()`, false},
		{`TABLE t1`, false},
		{`SHOW BINARY LOG STATUS`, false},

		// All the ones below this line should fail.

		// No support for stored procedures, events, triggers
		{`CALL abc()`, true},
		{`CREATE TRIGGER t BEFORE INSERT ON x FOR EACH ROW SET @a=1`, true},
		{`CREATE EVENT e ON SCHEDULE EVERY 1 DAY DO SET @a=1`, true},

		// MariaDB data types for UUID, IPv4 and IPv6
		{`CREATE TABLE t (u uuid)`, true},
		{`CREATE TABLE t (i inet4)`, true},
		{`CREATE TABLE t (i inet6)`, true},

		// MariaDB with system versioning
		{`CREATE TABLE t (i int PRIMARY KEY) WITH SYSTEM VERSIONING`, true},

		// MariaDB specific grant names
		{`GRANT BINLOG MONITOR ON *.* TO 'aaa'@'bbb'`, true},

		// MariaDB RETURNING
		{`DELETE FROM a RETURNING id,name`, true},

		// Unknown function
		{`SELECT xabc()`, true},

		// MySQL JSON extended support
		{`SELECT * FROM JSON_TABLE('null','$' COLUMNS( c1 INT PATH '$' )) jt`, true},
		{`SELECT JSON_VALUE('{"a": 5}', '$.a')`, true},

		// SELECT into a uservar
		{`SELECT VERSION() INTO @a`, true},

		// XML Support
		{`SELECT ExtractValue('<a>foo</a>','//a')`, true},

		// MySQL VALUES statement
		{`VALUES ROW(1)`, true},

		// MySQL Geospatial support
		{`CREATE TABLE t(g POINT)`, true},

		// MySQL binlog only syntax for logging CREATE TABLE ... SELECT
		// and CREATE TABLE ... SELECT itself
		{`CREATE TABLE t(id INT) START TRANSACTION`, true},
		{`CREATE TABLE t AS SELECT 1`, true},

		// MySQL Skip Locked
		{`SELECT 1 FOR UPDATE SKIP LOCKED`, true},

		// MySQL Invisible columns
		{`CREATE TABLE t(a INT, b INT INVISIBLE)`, true},

		// MySQL Lateral join
		{`SELECT * FROM LATERAL (SELECT 1)x`, true},

		// MySQL XA support
		{`XA START 'x'`, true},

		// MySQL Descending indexes
		{`CREATE TABLE t(a INT, INDEX(a DESC))`, true},

		// MySQL alias
		{`INSERT INTO t1(id) VALUES (1) AS abc`, true},

		// MySQL Table administration commands
		{`OPTIMIZE TABLE t`, true},
		{`REPAIR TABLE t`, true},
		{`CHECK TABLE t`, true},
		{`CHECKSUM TABLE t`, true},

		// MySQL Replication commands
		{`START REPLICA`, true},
		{`SHOW REPLICA STATUS`, true},
		{`SHOW REPLICAS`, true},
		{`SHOW BINLOG EVENTS`, true},

		// MySQL Cloning
		{`CLONE INSTANCE TO 'a'`, true},

		// MySQL GIPK
		{`CREATE TABLE t (
  my_row_id bigint unsigned NOT NULL AUTO_INCREMENT /*!80023 INVISIBLE */,
  a int DEFAULT NULL,
  PRIMARY KEY (my_row_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`, true},
	}

	for _, tc := range testcases {
		r := testQuery(tc.query, false)
		if tc.err && !r.HasError() {
			testQuery(tc.query, true) // re-run to show parsing
			t.Errorf("Expected error for %s but got none", tc.query)
		}
		if !tc.err && r.HasError() {
			testQuery(tc.query, true) // re-run to show parsing
			t.Errorf("Expected no error for %s but got some: %v", tc.query, r)
		}
	}
}
