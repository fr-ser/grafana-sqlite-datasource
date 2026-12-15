package plugin

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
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
		{"one argument", `SELECT $__unixEpochGroupSeconds(time)`, "unsupported number of arguments"},
		{"four arguments", `SELECT $__unixEpochGroupSeconds(time, 10, NULL, 1)`, "unsupported number of arguments"},
		{"interval that is not a number", `SELECT $__unixEpochGroupSeconds(time, ten)`, "could not convert 'ten' to an integer"},
		{"gap filling value other than NULL", `SELECT $__unixEpochGroupSeconds(time, 10, 0)`, "unsupported gap filling value of: `0`"},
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
