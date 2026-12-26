package metadata

import (
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/emirpasic/gods/maps/linkedhashmap"
)

type fakeExecutor struct {
	query string
	rows  []linkedhashmap.Map
}

func (f *fakeExecutor) Close() {}

func (f *fakeExecutor) Ping() error { return nil }

func (f *fakeExecutor) Exec(string) (driver.Result, error) { return nil, nil }

func (f *fakeExecutor) Query(query string) ([]linkedhashmap.Map, error) {
	f.query = query
	return f.rows, nil
}

func (f *fakeExecutor) GetConnectionID() string { return "1" }

func testRow(keyValues ...interface{}) linkedhashmap.Map {
	row := linkedhashmap.New()
	for i := 0; i+1 < len(keyValues); i += 2 {
		row.Put(keyValues[i], keyValues[i+1])
	}
	return *row
}

func TestShowSchemaTablesUsesSharedExecutor(t *testing.T) {
	exec := &fakeExecutor{rows: []linkedhashmap.Map{testRow("TABLE_NAME", "t1")}}
	reader := NewReader(exec)

	tables, err := reader.ShowSchemaTables("db")
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 1 || tables[0] != "t1" {
		t.Fatalf("tables = %v", tables)
	}
	if !strings.Contains(exec.query, "'db'") {
		t.Fatalf("query args were not expanded: %s", exec.query)
	}
}

func TestShowTableSizeMB(t *testing.T) {
	exec := &fakeExecutor{rows: []linkedhashmap.Map{testRow("Size", "2.5")}}
	reader := NewReader(exec)

	size, err := reader.ShowTableSizeMB("db", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if size != 2.5 {
		t.Fatalf("size = %v, want 2.5", size)
	}
}

func TestShowCreateTable(t *testing.T) {
	exec := &fakeExecutor{rows: []linkedhashmap.Map{testRow("CREATE TABLE", "CREATE TABLE `t1` (`id` int)")}}
	reader := NewReader(exec)

	ddl, err := reader.ShowCreateTable("db", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if ddl == "" {
		t.Fatal("empty DDL")
	}
	if !strings.Contains(exec.query, "show create table db.t1") {
		t.Fatalf("unexpected query: %s", exec.query)
	}
}
