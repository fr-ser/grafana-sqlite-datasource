package plugin

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

func TestApplyMacros(t *testing.T) {
	testCases := []struct {
		name, query, expected string
	}{
		{
			"simple",
			`SELECT $__unixEpochGroupSeconds(time, 10) AS window`,
			`SELECT cast((time / 10) as int) * 10 AS window`,
		},
		{
			"nested function call",
			`SELECT $__unixEpochGroupSeconds(strftime('%s', date), 60) AS window`,
			`SELECT cast((strftime('%s', date) / 60) as int) * 60 AS window`,
		},
		{
			"parentheses and commas in quotes",
			`SELECT $__unixEpochGroupSeconds(coalesce("a,)b", ')(,'), 5) AS window`,
			`SELECT cast((coalesce("a,)b", ')(,') / 5) as int) * 5 AS window`,
		},
		{
			"escaped quote",
			`SELECT $__unixEpochGroupSeconds(length('it''s,)'), 5)`,
			`SELECT cast((length('it''s,)') / 5) as int) * 5`,
		},
		{
			"multiple macros and spaces",
			`SELECT $__unixEpochGroupSeconds( a , 10 ), $__unixEpochGroupSeconds(b, 20)`,
			`SELECT cast((a / 10) as int) * 10, cast((b / 20) as int) * 20`,
		},
		{
			"unknown macros are kept",
			`SELECT $__unknown(a, (b)) , $__unixEpochGroupSeconds(c, 1)`,
			`SELECT $__unknown(a, (b)) , cast((c / 1) as int) * 1`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			queryConfig := queryConfigStruct{FinalQuery: testCase.query}
			if err := applyMacros(&queryConfig); err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if diff := cmp.Diff(testCase.expected, queryConfig.FinalQuery); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestApplyMacrosErrors(t *testing.T) {
	testCases := []struct {
		name, query, expectedError string
	}{
		{"zero interval", `SELECT $__unixEpochGroupSeconds(time, 0, NULL)`, "must be a positive number"},
		{"negative interval", `SELECT $__unixEpochGroupSeconds(time, -60, NULL)`, "must be a positive number"},
		{"zero interval without gap filling", `SELECT $__unixEpochGroupSeconds(time, 0)`, "must be a positive number"},
		{"missing parenthesis", `SELECT $__unixEpochGroupSeconds(time, 10`, "missing closing parenthesis"},
		{"unclosed quote", `SELECT $__unixEpochGroupSeconds('time, 10)`, "missing closing parenthesis"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			queryConfig := queryConfigStruct{FinalQuery: testCase.query}
			err := applyMacros(&queryConfig)
			if err == nil || !strings.Contains(err.Error(), testCase.expectedError) {
				t.Errorf("expected an error containing %q, got: %v", testCase.expectedError, err)
			}
		})
	}
}

func TestNonPositiveIntervalsReturnAnErrorInsteadOfHanging(t *testing.T) {
	dbPath, cleanup := createTmpDB(`
		CREATE TABLE test(time INTEGER, value INTEGER);
		INSERT INTO test(time, value) VALUES (0, 1), (600, 2);
	`)
	defer cleanup()

	for _, interval := range []string{"0", "-60"} {
		dataQuery := getDataQuery(queryModel{
			QueryText: `SELECT time, $__unixEpochGroupSeconds(time, ` + interval +
				`, NULL) as window, value FROM test ORDER BY time`,
			TimeColumns: []string{"time"},
		})

		done := make(chan error, 1)
		go func() { done <- query(dataQuery, pluginConfig{Path: dbPath}, context.Background()).Error }()

		select {
		case err := <-done:
			if err == nil {
				t.Errorf("expected an error for the interval %s", interval)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("the query with the interval %s did not finish", interval)
		}
	}
}

func TestGapFillingWithAColumnOfOnlyNullValues(t *testing.T) {
	dbPath, cleanup := createTmpDB(`
		CREATE TABLE test(time INTEGER, value INTEGER);
		INSERT INTO test(time, value) VALUES (0, 1), (30, 2);
	`)
	defer cleanup()

	dataQuery := getDataQuery(queryModel{
		QueryText: `SELECT $__unixEpochGroupSeconds(time, 10, NULL) as window, NULL as empty, value
			FROM test ORDER BY time`,
		TimeColumns: []string{"window"},
	})
	dataQuery.QueryType = tableType

	response := query(dataQuery, pluginConfig{Path: dbPath}, context.Background())
	if response.Error != nil {
		t.Fatalf("unexpected error: %s", response.Error)
	}

	expectedFrame := data.NewFrame(
		"",
		data.NewField("window", nil, []*time.Time{
			unixTimePointer(0), unixTimePointer(10), unixTimePointer(20), unixTimePointer(30),
		}),
		data.NewField("empty", nil, []*float64{nil, nil, nil, nil}),
		data.NewField("value", nil, []*int64{intPointer(1), nil, nil, intPointer(2)}),
	)
	expectedFrame.Meta = &data.FrameMeta{
		ExecutedQueryString: `SELECT cast((time / 10) as int) * 10 as window, NULL as empty, value
			FROM test ORDER BY time`,
	}

	if diff := cmp.Diff(expectedFrame, response.Frames[0], cmpOption...); diff != "" {
		t.Error(diff)
	}
}

func TestGapFillingIsLimitedInRows(t *testing.T) {
	dbPath, cleanup := createTmpDB(`
		CREATE TABLE test(time INTEGER, value INTEGER);
		INSERT INTO test(time, value) VALUES (0, 1), (315360000, 2);
	`)
	defer cleanup()

	dataQuery := getDataQuery(queryModel{
		QueryText:   `SELECT $__unixEpochGroupSeconds(time, 1, NULL) as window, value FROM test ORDER BY time`,
		TimeColumns: []string{"window"},
	})

	response := query(dataQuery, pluginConfig{Path: dbPath}, context.Background())
	if response.Error == nil || !strings.Contains(response.Error.Error(), "more than 1000000 rows") {
		t.Errorf("expected an error about too many rows, got: %v", response.Error)
	}
}
