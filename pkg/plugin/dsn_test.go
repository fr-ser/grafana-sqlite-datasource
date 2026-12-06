package plugin

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func TestQueryOnlyEnabled(t *testing.T) {
	testCases := []struct {
		pathOptions string
		expected    bool
	}{
		{"", false},
		{"_pragma=query_only(1)", true},
		{"_pragma=query_only(0)", false},
		{"_pragma=QUERY_ONLY( ON )", true},
		{"_pragma=query_only%3Dtrue", true},
		{"_pragma=main.query_only(yes)", true},
		{"_pragma=query_only(false)", false},
		{"_pragma=foreign_keys(1)", false},
		{"_pragma=foreign_keys(1)&_pragma=query_only(1)", true},
		{"_pragma=query_only(1)&_pragma=query_only(0)", false},
		{"_pragma=query_only(0)&_query_only=1", true},
		{"_pragma=query_only(1)&_query_only=off", false},
		{"_pragma=query_only(1)&mode=rw", true},
		// options the driver cannot parse count as enabled
		{"_pragma=query_only(0)&%zz", true},
	}

	for _, testCase := range testCases {
		if actual := queryOnlyEnabled(testCase.pathOptions); actual != testCase.expected {
			t.Errorf("queryOnlyEnabled(%q) = %v, expected %v", testCase.pathOptions, actual, testCase.expected)
		}
	}
}

func TestBuildDSN(t *testing.T) {
	testCases := []struct {
		pathPrefix, path, pathOptions, expected string
	}{
		{"file:", "/data/x.db", "", "file:/data/x.db"},
		{"file:", "/data/x.db", "_pragma=foreign_keys(1)", "file:/data/x.db?_pragma=foreign_keys(1)"},
		{"file:", "/data/x.db?cache=private", "_pragma=foreign_keys(1)", "file:/data/x.db?cache=private&_pragma=foreign_keys(1)"},
		{"file:", "/data/x.db", "_pragma=query_only(1)", "file:/data/x.db?_pragma=query_only(1)&mode=ro"},
		{"file:", "/data/x.db?foo=1#fragment", "_pragma=query_only(1)", "file:/data/x.db?foo=1&_pragma=query_only(1)&mode=ro"},
		{"", "/data/x.db", "_pragma=query_only(1)", "file:///data/x.db?_pragma=query_only(1)&mode=ro"},
		{"", "data/a?b#c%.db", "_pragma=query_only(1)", "file:data/a%3fb%23c%25.db?_pragma=query_only(1)&mode=ro"},
		{"", "/data/x.db", "", "/data/x.db"},
	}

	for _, testCase := range testCases {
		actual := buildDSN(testCase.pathPrefix, testCase.path, testCase.pathOptions)
		if actual != testCase.expected {
			t.Errorf(
				"buildDSN(%q, %q, %q) = %q, expected %q",
				testCase.pathPrefix, testCase.path, testCase.pathOptions, actual, testCase.expected,
			)
		}
	}
}

// newTestDataSource creates a data source like Grafana does, including the default path options
func newTestDataSource(t *testing.T, pathPrefix string, path string, pathOptions string) *sqliteDatasource {
	t.Helper()
	jsonData, _ := json.Marshal(map[string]string{
		"path": path, "pathPrefix": pathPrefix, "pathOptions": pathOptions,
	})
	instance, err := NewDataSource(
		context.Background(), backend.DataSourceInstanceSettings{JSONData: jsonData},
	)
	if err != nil {
		t.Fatal(err)
	}
	return instance.(*sqliteDatasource)
}

func countRows(t *testing.T, dbPath string) int {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	var count int
	if err := db.QueryRow("SELECT count(*) FROM test").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestQueriesCannotWriteToTheDatabaseByDefault(t *testing.T) {
	queries := []string{
		"DELETE FROM test",
		"PRAGMA query_only=0; DELETE FROM test",
		"PRAGMA query_only=0; DELETE FROM test; SELECT 1",
		"PRAGMA main.query_only = false; INSERT INTO test VALUES (3); SELECT 1",
	}
	configs := []struct{ name, pathPrefix, pathSuffix, pathOptions string }{
		{"file prefix", "file:", "", ""},
		{"no prefix", "", "", ""},
		{"query parameters in the path", "file:", "?foo=1", ""},
		{"explicit query_only", "file:", "", "_pragma=query_only(1)"},
		{"other path options", "file:", "", "_pragma=foreign_keys(1)"},
	}

	for _, config := range configs {
		for _, queryText := range queries {
			t.Run(config.name+": "+queryText, func(t *testing.T) {
				dbPath, cleanup := createTmpDB(`CREATE TABLE test(value INTEGER); INSERT INTO test VALUES (1), (2);`)
				defer cleanup()
				ds := newTestDataSource(t, config.pathPrefix, dbPath+config.pathSuffix, config.pathOptions)

				response := query(getDataQuery(queryModel{QueryText: queryText}), ds.pluginConfig, context.Background())
				if response.Error == nil {
					t.Error("expected an error for a writing query")
				}
				if count := countRows(t, dbPath); count != 2 {
					t.Errorf("expected the 2 rows to be unchanged, but got %d rows", count)
				}
			})
		}
	}
}

func TestQueriesCanWriteWhenQueryOnlyIsTurnedOffExplicitly(t *testing.T) {
	dbPath, cleanup := createTmpDB(`CREATE TABLE test(value INTEGER); INSERT INTO test VALUES (1), (2);`)
	defer cleanup()
	ds := newTestDataSource(t, "file:", dbPath, "_pragma=query_only(0)")

	response := query(getDataQuery(queryModel{QueryText: "DELETE FROM test"}), ds.pluginConfig, context.Background())
	if response.Error != nil {
		t.Errorf("unexpected error: %s", response.Error)
	}
	if count := countRows(t, dbPath); count != 0 {
		t.Errorf("expected all rows to be deleted, but got %d rows", count)
	}
}

func TestQueriesCanWriteWhenTheQueryOnlyOptionIsDisabled(t *testing.T) {
	t.Setenv("GF_PLUGIN_UNSAFE_DISABLE_QUERY_ONLY_PATH_OPTION", "true")
	dbPath, cleanup := createTmpDB(`CREATE TABLE test(value INTEGER); INSERT INTO test VALUES (1), (2);`)
	defer cleanup()
	ds := newTestDataSource(t, "file:", dbPath, "")

	response := query(getDataQuery(queryModel{QueryText: "DELETE FROM test"}), ds.pluginConfig, context.Background())
	if response.Error != nil {
		t.Errorf("unexpected error: %s", response.Error)
	}
	if count := countRows(t, dbPath); count != 0 {
		t.Errorf("expected all rows to be deleted, but got %d rows", count)
	}
}

func TestReadOnlyQueriesWorkForWALDatabases(t *testing.T) {
	dbPath, cleanup := createTmpDB(
		`PRAGMA journal_mode=WAL; CREATE TABLE test(value INTEGER); INSERT INTO test VALUES (1), (2);`,
	)
	defer cleanup()

	for _, pathPrefix := range []string{"file:", ""} {
		ds := newTestDataSource(t, pathPrefix, dbPath, "")
		response := query(
			getDataQuery(queryModel{QueryText: "SELECT count(*) AS count FROM test"}),
			ds.pluginConfig,
			context.Background(),
		)
		if response.Error != nil {
			t.Fatalf("unexpected error with prefix %q: %s", pathPrefix, response.Error)
		}
		if value := response.Frames[0].Fields[0].At(0).(*int64); *value != 2 {
			t.Errorf("expected a count of 2 with prefix %q, got %d", pathPrefix, *value)
		}

		health, _ := ds.CheckHealth(context.Background(), nil)
		if health.Status != backend.HealthStatusOk {
			t.Errorf("expected a healthy data source with prefix %q, got: %s", pathPrefix, health.Message)
		}
	}
}
