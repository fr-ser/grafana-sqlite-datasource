package plugin

import (
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

func TestUnixEpochGroupSeconds(t *testing.T) {
	const seedSQL = `CREATE TABLE test(time INTEGER, value INTEGER);
		INSERT INTO test(time, value) VALUES (4, 1), (13, 2), (34, 4);`

	testCases := []struct {
		name          string
		seedSQL       string
		queryType     string
		queryText     string
		timeColumns   []string
		executedQuery string
		// the frames without the meta data (every frame has the executed query)
		expected []*data.Frame
	}{
		{
			name:          "without gap filling in a table",
			seedSQL:       seedSQL,
			queryType:     tableType,
			queryText:     `SELECT $__unixEpochGroupSeconds("time", 10) as window, value FROM test`,
			executedQuery: `SELECT cast(("time" / 10) as int) * 10 as window, value FROM test`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("window", nil, []*int64{new(int64(0)), new(int64(10)), new(int64(30))}),
				data.NewField("value", nil, []*int64{new(int64(1)), new(int64(2)), new(int64(4))}),
			)},
		},
		{
			name:          "without gap filling in a time series",
			seedSQL:       seedSQL,
			queryType:     timeSeriesType,
			queryText:     `SELECT $__unixEpochGroupSeconds("time", 10) as window, value FROM test`,
			timeColumns:   []string{"window"},
			executedQuery: `SELECT cast(("time" / 10) as int) * 10 as window, value FROM test`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("window", nil, []*time.Time{
					new(time.Unix(0, 0)), new(time.Unix(10, 0)), new(time.Unix(30, 0)),
				}),
				data.NewField("value", nil, []*int64{new(int64(1)), new(int64(2)), new(int64(4))}),
			)},
		},
		{
			name:          "gap filling in a table",
			seedSQL:       seedSQL,
			queryType:     tableType,
			queryText:     `SELECT $__unixEpochGroupSeconds("time", 10, NULL) as window, value FROM test`,
			timeColumns:   []string{"window"},
			executedQuery: `SELECT cast(("time" / 10) as int) * 10 as window, value FROM test`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("window", nil, []*time.Time{
					new(time.Unix(0, 0)), new(time.Unix(10, 0)), new(time.Unix(20, 0)), new(time.Unix(30, 0)),
				}),
				data.NewField("value", nil, []*int64{new(int64(1)), new(int64(2)), nil, new(int64(4))}),
			)},
		},
		{
			name: "gap filling of multiple missing rows in a time series",
			seedSQL: `CREATE TABLE test(time INTEGER, value INTEGER);
				INSERT INTO test(time, value) VALUES (4, 1), (13, 2), (44, 5);`,
			queryType:     timeSeriesType,
			queryText:     `SELECT $__unixEpochGroupSeconds("time", 10, NULL) as window, value FROM test`,
			timeColumns:   []string{"window"},
			executedQuery: `SELECT cast(("time" / 10) as int) * 10 as window, value FROM test`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("window", nil, []*time.Time{
					new(time.Unix(0, 0)), new(time.Unix(10, 0)), new(time.Unix(20, 0)),
					new(time.Unix(30, 0)), new(time.Unix(40, 0)),
				}),
				data.NewField("value", nil, []*int64{new(int64(1)), new(int64(2)), nil, nil, new(int64(5))}),
			)},
		},
		{
			// the first time column is filled, the other ones get NULL values
			name: "gap filling with multiple time columns",
			seedSQL: `CREATE TABLE test(time INTEGER, other_time INTEGER, value INTEGER);
				INSERT INTO test(time, other_time, value) VALUES (4, 11, 1), (13, 12, 2), (34, 13, 4);`,
			queryType:     tableType,
			queryText:     `SELECT $__unixEpochGroupSeconds("time", 10, NULL) as window, other_time, value FROM test`,
			timeColumns:   []string{"window", "other_time"},
			executedQuery: `SELECT cast(("time" / 10) as int) * 10 as window, other_time, value FROM test`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("window", nil, []*time.Time{
					new(time.Unix(0, 0)), new(time.Unix(10, 0)), new(time.Unix(20, 0)), new(time.Unix(30, 0)),
				}),
				data.NewField("other_time", nil, []*time.Time{
					new(time.Unix(11, 0)), new(time.Unix(12, 0)), nil, new(time.Unix(13, 0)),
				}),
				data.NewField("value", nil, []*int64{new(int64(1)), new(int64(2)), nil, new(int64(4))}),
			)},
		},
		{
			name: "gap filling with a column of only NULL values",
			seedSQL: `CREATE TABLE test(time INTEGER, value INTEGER);
				INSERT INTO test(time, value) VALUES (0, 1), (30, 2);`,
			queryType:     tableType,
			queryText:     `SELECT $__unixEpochGroupSeconds(time, 10, NULL) as window, NULL as empty, value FROM test`,
			timeColumns:   []string{"window"},
			executedQuery: `SELECT cast((time / 10) as int) * 10 as window, NULL as empty, value FROM test`,
			expected: []*data.Frame{data.NewFrame("",
				data.NewField("window", nil, []*time.Time{
					new(time.Unix(0, 0)), new(time.Unix(10, 0)), new(time.Unix(20, 0)), new(time.Unix(30, 0)),
				}),
				data.NewField("empty", nil, []*float64{nil, nil, nil, nil}),
				data.NewField("value", nil, []*int64{new(int64(1)), nil, nil, new(int64(2))}),
			)},
		},
		{
			// the rows are filled before the long time series is split into a frame per series
			name: "gap filling of a time series with multiple series",
			seedSQL: `CREATE TABLE test(time INTEGER, value REAL, name TEXT);
				INSERT INTO test(time, value, name) VALUES (11, 11.1, 'one'), (32, 22.2, 'two');`,
			queryType:     timeSeriesType,
			queryText:     `SELECT $__unixEpochGroupSeconds("time", 10, NULL) as window, name, value FROM test`,
			timeColumns:   []string{"window"},
			executedQuery: `SELECT cast(("time" / 10) as int) * 10 as window, name, value FROM test`,
			expected: []*data.Frame{
				data.NewFrame("",
					data.NewField("window", nil, []time.Time{time.Unix(10, 0), time.Unix(20, 0), time.Unix(30, 0)}),
					data.NewField("value", data.Labels{"name": "one"}, []*float64{new(11.1), nil, nil}),
				),
				data.NewFrame("",
					data.NewField("window", nil, []time.Time{time.Unix(10, 0), time.Unix(20, 0), time.Unix(30, 0)}),
					data.NewField("value", data.Labels{"name": "two"}, []*float64{nil, nil, new(22.2)}),
				),
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dbPath := createTmpDB(t, testCase.seedSQL)
			for _, frame := range testCase.expected {
				frame.Meta = &data.FrameMeta{ExecutedQueryString: testCase.executedQuery}
			}

			dataQuery := newQuery(testCase.queryType, testCase.queryText, testCase.timeColumns...)
			response := query(dataQuery, pluginConfig{Path: dbPath}, t.Context())

			requireFrames(t, response, testCase.expected...)
		})
	}
}

func TestGapFillingErrors(t *testing.T) {
	testCases := []struct {
		name, values, timeColumn, expectedError string
	}{
		{"no time column", "(4, 1), (13, 2)", "not_found_column", "no time column found"},
		{"unordered time column", "(14, 1), (23, 2), (4, 4)", "window", "unordered time value"},
		{"NULL in the time column", "(14, 1), (NULL, 2), (24, 4)", "window", "NULL value in time column"},
		{"NULL in the first row of the time column", "(NULL, 1), (14, 2)", "window", "NULL value in time column"},
		{"too many rows", "(0, 1), (315360000, 2)", "window", "more than 1000000 rows"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dbPath := createTmpDB(t, `CREATE TABLE test(time INTEGER, value INTEGER);
				INSERT INTO test(time, value) VALUES `+testCase.values)

			dataQuery := newQuery(
				tableType, `SELECT $__unixEpochGroupSeconds("time", 1, NULL) as window, value FROM test`, testCase.timeColumn,
			)
			response := query(dataQuery, pluginConfig{Path: dbPath}, t.Context())

			requireError(t, response, testCase.expectedError)
		})
	}
}
