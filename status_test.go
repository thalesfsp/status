package status_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/thalesfsp/status"
)

func TestStatusStringer(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		value status.Status
		want  string
	}{
		{name: "lifecycle", value: status.Created, want: "created"},
		{name: "legacy running identifier", value: status.Runnning, want: "running"},
		{name: "legacy missing value", value: status.Missing, want: "missed"},
		{name: "zero value", value: status.Status(""), want: ""},
		{name: "caller-defined value", value: status.Status("Needs review"), want: "Needs review"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var value fmt.Stringer = testCase.value

			if got := value.String(); got != testCase.want {
				t.Fatalf("String() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestStatusJSONContract(t *testing.T) {
	t.Parallel()

	const stored = `"missed"`

	var value status.Status

	err := json.Unmarshal([]byte(stored), &value)
	if err != nil {
		t.Fatalf("decode stored status: %v", err)
	}

	if value != status.Missing {
		t.Fatalf("decoded status = %q, want %q", value, status.Missing)
	}

	data, err := json.Marshal(status.Missing)
	if err != nil {
		t.Fatalf("encode missing status: %v", err)
	}

	if got := string(data); got != stored {
		t.Fatalf("encoded status = %q, want %q", got, stored)
	}
}
