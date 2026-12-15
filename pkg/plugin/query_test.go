package plugin

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

// createTmpDB creates a database in a temporary directory with the seed SQL and returns its path.
func createTmpDB(t *testing.T, seedSQL string) string {
	t.Helper()
	return createDB(t, filepath.Join(t.TempDir(), "data.db"), seedSQL)
}

// createDB creates a database at the path with the seed SQL (can be empty) and returns the path.
func createDB(t *testing.T, path string, seedSQL string) string {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if seedSQL != "" {
		if _, err := db.Exec(seedSQL); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

// newQuery creates the query of the query editor: the query text, the format (queryType) and the time columns.
func newQuery(queryType string, queryText string, timeColumns ...string) backend.DataQuery {
	jsonData, _ := json.Marshal(queryModel{QueryText: queryText, TimeColumns: timeColumns})
	return backend.DataQuery{QueryType: queryType, JSON: jsonData}
}

// newFrame creates a frame as the plugin returns it, with the executed query in the meta data.
func newFrame(executedQuery string, fields ...*data.Field) *data.Frame {
	frame := data.NewFrame("", fields...)
	frame.Meta = &data.FrameMeta{ExecutedQueryString: executedQuery}
	return frame
}

// requireFrames fails the test if the response has an error or other than the expected frames.
func requireFrames(t *testing.T, response backend.DataResponse, expected ...*data.Frame) {
	t.Helper()
	if response.Error != nil {
		t.Fatalf("unexpected error: %s", response.Error)
	}
	if diff := cmp.Diff(expected, []*data.Frame(response.Frames), data.FrameTestCompareOptions()...); diff != "" {
		t.Error(diff)
	}
}

// requireError fails the test if the response has no error containing the text.
func requireError(t *testing.T, response backend.DataResponse, text string) {
	t.Helper()
	if response.Error == nil || !strings.Contains(response.Error.Error(), text) {
		t.Errorf("expected an error containing %q, got: %v", text, response.Error)
	}
}

func TestQuery(t *testing.T) {
	testCases := []struct {
		name        string
		seedSQL     string
		queryType   string
		queryText   string
		timeColumns []string
		// the frames without the meta data (every frame has the query text as the executed query)
		expected []*data.Frame
	}{
		{
			name:      "no result columns",
			queryText: "-- not a query",
			expected:  []*data.Frame{data.NewFrame("")},
		},
		{
			name:      "no rows and no declared column types",
			queryText: "SELECT 1 as foo WHERE false",
			expected:  []*data.Frame{data.NewFrame("", data.NewField("foo", nil, []*float64{}))},
		},
		{
			name: "no rows and declared column types",
			seedSQL: `CREATE TABLE test(time INTEGER, value REAL, name TEXT);
				INSERT INTO test(time, value, name) VALUES (21, 21.1, 'one'), (22, 22.2, 'two');`,
			queryText: "SELECT * FROM test WHERE false",
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*int64{}),
				data.NewField("value", nil, []*float64{}),
				data.NewField("name", nil, []*string{}),
			)},
		},
		{
			name: "declared column types",
			seedSQL: `CREATE TABLE test(time INTEGER, value REAL, name TEXT);
				INSERT INTO test(time, value, name) VALUES (1, 1.1, 'one'), (2, 2.2, 'two'), (3, 3.3, 'three');`,
			queryText: "SELECT * FROM test",
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*int64{new(int64(1)), new(int64(2)), new(int64(3))}),
				data.NewField("value", nil, []*float64{new(1.1), new(2.2), new(3.3)}),
				data.NewField("name", nil, []*string{new("one"), new("two"), new("three")}),
			)},
		},
		{
			name: "column types inferred from the values",
			queryText: `WITH some_tmp_table(time, value, name) AS (
				SELECT * FROM (VALUES (1, 1.1, 'one'), (2, 2.2, 'two'), (3, 3.3, 'three'))
			) SELECT * FROM some_tmp_table`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*int64{new(int64(1)), new(int64(2)), new(int64(3))}),
				data.NewField("value", nil, []*float64{new(1.1), new(2.2), new(3.3)}),
				data.NewField("name", nil, []*string{new("one"), new("two"), new("three")}),
			)},
		},
		{
			name: "integers and floats in a numeric column",
			seedSQL: `CREATE TABLE test(first NUMERIC, second NUMERIC);
				INSERT INTO test(first, second) VALUES (1, 1.1), (2.2, 2);`,
			queryText: "SELECT * FROM test",
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("first", nil, []*float64{new(1.0), new(2.2)}),
				data.NewField("second", nil, []*float64{new(1.1), new(2.0)}),
			)},
		},
		{
			name: "null values and declared column types",
			seedSQL: `CREATE TABLE test(time INTEGER, value REAL, name TEXT);
				INSERT INTO test(time, value, name) VALUES (NULL, 1.1, 'one'), (2, NULL, 'two'), (3, 3.3, NULL);`,
			queryText: "SELECT * FROM test",
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*int64{nil, new(int64(2)), new(int64(3))}),
				data.NewField("value", nil, []*float64{new(1.1), nil, new(3.3)}),
				data.NewField("name", nil, []*string{new("one"), new("two"), nil}),
			)},
		},
		{
			name: "null values and column types inferred from the values",
			queryText: `WITH some_tmp_table(time, value, name) AS (
				SELECT * FROM (VALUES (NULL, 1.1, 'one'), (2, NULL, 'two'), (3, 3.3, NULL))
			) SELECT * FROM some_tmp_table`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*int64{nil, new(int64(2)), new(int64(3))}),
				data.NewField("value", nil, []*float64{new(1.1), nil, new(3.3)}),
				data.NewField("name", nil, []*string{new("one"), new("two"), nil}),
			)},
		},
		{
			name:      "float values in a string column keep their precision",
			queryText: "SELECT 'text' AS value UNION ALL SELECT 0.00000012345 UNION ALL SELECT 1.5",
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("value", nil, []*string{new("text"), new("0.00000012345"), new("1.5")}),
			)},
		},
		{
			// the plugin must be built with the JSON extension of SQLite
			name:      "JSON functions",
			queryText: `SELECT json_array_length('[1,2,3,4]') as value;`,
			expected:  []*data.Frame{data.NewFrame("", data.NewField("value", nil, []*int64{new(int64(4))}))},
		},
		{
			// the SQLite driver returns parsable text values of DATE, DATETIME and TIMESTAMP columns as time.Time
			name: "DATETIME column as time column",
			seedSQL: `CREATE TABLE test(id INTEGER, created DATETIME);
				INSERT INTO test(id, created) VALUES
				(1, '2020-01-01 10:00:00'), (2, '2020-01-01T10:10:00.5Z'), (3, NULL), (4, 1577873400);`,
			queryText:   "SELECT created FROM test ORDER BY id",
			timeColumns: []string{"created"},
			expected: []*data.Frame{data.NewFrame("", data.NewField("created", nil, []*time.Time{
				new(time.Date(2020, 1, 1, 10, 0, 0, 0, time.UTC)),
				new(time.Date(2020, 1, 1, 10, 10, 0, 500000000, time.UTC)),
				nil,
				new(time.Date(2020, 1, 1, 10, 10, 0, 0, time.UTC)),
			}))},
		},
		{
			name: "DATETIME column as string column",
			seedSQL: `CREATE TABLE test(id INTEGER, created DATETIME);
				INSERT INTO test(id, created) VALUES (1, '2020-01-01 10:00:00'), (2, '2020-01-01T10:10:00.5Z'), (3, NULL);`,
			queryText: "SELECT created FROM test ORDER BY id",
			expected: []*data.Frame{data.NewFrame("", data.NewField("created", nil, []*string{
				new("2020-01-01T10:00:00Z"), new("2020-01-01T10:10:00.5Z"), nil,
			}))},
		},
		{
			// a table query is not converted to a time series, even with a time column
			name: "time column of integers and floats in a table",
			seedSQL: `CREATE TABLE test(time INTEGER, value REAL, name TEXT);
				INSERT INTO test(time, value, name) VALUES (21.0, 21.1, 'one'), (22.3, 22.2, 'two'), (23, 23.3, 'three');`,
			queryType:   tableType,
			queryText:   "SELECT * FROM test",
			timeColumns: []string{"time"},
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*time.Time{
					new(time.Unix(21, 0)), new(time.Unix(22, 300000000)), new(time.Unix(23, 0)),
				}),
				data.NewField("value", nil, []*float64{new(21.1), new(22.2), new(23.3)}),
				data.NewField("name", nil, []*string{new("one"), new("two"), new("three")}),
			)},
		},
		{
			name: "time column of RFC3339 strings",
			seedSQL: `CREATE TABLE test(time_string TEXT);
				INSERT INTO test VALUES ('1970-01-01T00:00:21Z'), ('1970-01-01T00:00:22.300Z');`,
			queryText:   "SELECT * FROM test",
			timeColumns: []string{"time_string"},
			expected: []*data.Frame{data.NewFrame("", data.NewField("time_string", nil, []*time.Time{
				new(time.Unix(21, 0)), new(time.Unix(22, 300000000)),
			}))},
		},
		{
			// common in SQLite, as strftime('%s', 'now') returns a string
			name:        "time column of unix timestamps as strings",
			seedSQL:     `CREATE TABLE test(time TEXT); INSERT INTO test VALUES ('21'), ('22.3');`,
			queryText:   "SELECT * FROM test",
			timeColumns: []string{"time"},
			expected: []*data.Frame{data.NewFrame("", data.NewField("time", nil, []*time.Time{
				new(time.Unix(21, 0)), new(time.Unix(22, 300000000)),
			}))},
		},
		{
			name:        "time series without rows and without declared column types",
			queryType:   timeSeriesType,
			queryText:   "SELECT 1 as time, 2 as value WHERE FALSE",
			timeColumns: []string{"time"},
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*time.Time{}),
				data.NewField("value", nil, []*float64{}),
			)},
		},
		{
			name: "wide time series",
			seedSQL: `CREATE TABLE test(time INTEGER, value REAL);
				INSERT INTO test(time, value) VALUES (21, 21.1), (22.0, 22.2);`,
			queryType:   timeSeriesType,
			queryText:   "SELECT * FROM test",
			timeColumns: []string{"time"},
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("time", nil, []*time.Time{new(time.Unix(21, 0)), new(time.Unix(22, 0))}),
				data.NewField("value", nil, []*float64{new(21.1), new(22.2)}),
			)},
		},
		{
			// the long time series is converted to a wide one and returned as a frame per series
			name: "long time series",
			seedSQL: `CREATE TABLE test(time INTEGER, value REAL, name TEXT);
				INSERT INTO test(time, value, name) VALUES (21, 21.1, 'one'), (22, 22.2, 'two');`,
			queryType:   timeSeriesType,
			queryText:   "SELECT * FROM test",
			timeColumns: []string{"time"},
			expected: []*data.Frame{
				data.NewFrame("",
					data.NewField("time", nil, []time.Time{time.Unix(21, 0), time.Unix(22, 0)}),
					data.NewField("value", data.Labels{"name": "one"}, []*float64{new(21.1), nil}),
				),
				data.NewFrame("",
					data.NewField("time", nil, []time.Time{time.Unix(21, 0), time.Unix(22, 0)}),
					data.NewField("value", data.Labels{"name": "two"}, []*float64{nil, new(22.2)}),
				),
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dbPath := createTmpDB(t, testCase.seedSQL)
			for _, frame := range testCase.expected {
				frame.Meta = &data.FrameMeta{ExecutedQueryString: testCase.queryText}
			}

			dataQuery := newQuery(testCase.queryType, testCase.queryText, testCase.timeColumns...)
			response := query(dataQuery, pluginConfig{Path: dbPath}, t.Context())

			requireFrames(t, response, testCase.expected...)
		})
	}
}

func TestQueryReplacesTheTimeRangeVariables(t *testing.T) {
	dataQuery := newQuery(tableType, "SELECT $__from AS a, $__to AS b")
	dataQuery.TimeRange.From = time.UnixMilli(123456)
	dataQuery.TimeRange.To = time.UnixMilli(456789)

	response := query(dataQuery, pluginConfig{Path: createTmpDB(t, "")}, t.Context())

	requireFrames(t, response, newFrame("SELECT 123456 AS a, 456789 AS b",
		data.NewField("a", nil, []*int64{new(int64(123456))}),
		data.NewField("b", nil, []*int64{new(int64(456789))}),
	))
}

func TestQueryErrors(t *testing.T) {
	t.Run("invalid query JSON", func(t *testing.T) {
		dataQuery := backend.DataQuery{JSON: []byte(`not even json`)}
		response := query(dataQuery, pluginConfig{Path: createTmpDB(t, "")}, t.Context())
		requireError(t, response, "invalid character")
	})

	t.Run("attaching a database with the default attach limit", func(t *testing.T) {
		dataQuery := newQuery(tableType, "ATTACH DATABASE ':memory:' AS test_name; SELECT 1")
		response := query(dataQuery, pluginConfig{Path: createTmpDB(t, ""), AttachLimit: new(int64(0))}, t.Context())
		requireError(t, response, "too many attached databases")
	})
}

func TestQueryShouldFailForBlockedPaths(t *testing.T) {
	t.Setenv("GF_PLUGIN_BLOCK_LIST", "secret")

	testCases := []struct{ name, pathPrefix, path, expectedError string }{
		{"term of GF_PLUGIN_BLOCK_LIST", "file:", "/data/secret.db", "path contains blocked term from GF_PLUGIN_BLOCK_LIST"},
		// "grafana.db" (default blocklist) only appears in the concatenated path prefix and path
		{"blocked term split across the prefix and the path", "file:/var/lib/graf", "ana.db", "path contains blocked term"},
		{"malformed URL encoding", "file:", "/fixtures/g%72afana.db#%zz", `invalid URL escape "%zz"`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			config := pluginConfig{PathPrefix: testCase.pathPrefix, Path: testCase.path}
			response := query(newQuery(tableType, "SELECT 1"), config, t.Context())
			requireError(t, response, testCase.expectedError)
		})
	}
}
