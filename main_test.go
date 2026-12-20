package main

import (
	"testing"

	"google.golang.org/api/sheets/v4"
)

func TestCheckTestIDs(t *testing.T) {
	tests := []struct {
		name   string
		rows   [][]any
		status status
		detail string
	}{
		{
			"distinct IDs and sparse rows",
			[][]any{{"x", "testId"}, {"x", "Case"}, nil, {"x"}, {"x", nil}, {"x", "case"}, {"x", "a b"}},
			statusOK, "all valid",
		},
		{
			"repeated IDs refer back to the first occurrence",
			[][]any{{"", "alpha"}, nil, {"", "alpha"}, {"", "alpha"}},
			statusWarn, "row 4 duplicates row 2; row 5 duplicates row 2",
		},
		{
			"trim for comparison without printing the ID",
			[][]any{{"", "\talpha"}, {"", "alpha "}},
			statusWarn, "whitespace in row 2; whitespace in row 3; row 3 duplicates row 2",
		},
		{
			"blank IDs do not form a duplicate group",
			[][]any{{"", ""}, {"", " "}, {"", ""}},
			statusWarn, "whitespace in row 3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := append([][]any{{"disabledUntil", "testId"}}, tt.rows...)
			vr := &sheets.ValueRange{Values: values}
			col, _, schema := checkSchemaValid(vr, "example")
			if schema.status != statusOK {
				t.Fatal(schema)
			}
			got := checkTestIDs(vr, col)
			if got.status != tt.status || got.detail != tt.detail {
				t.Errorf("got %+v, want status %v, detail %q", got, tt.status, tt.detail)
			}
		})
	}
}
