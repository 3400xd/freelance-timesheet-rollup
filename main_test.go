package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestReport(t *testing.T) {
	data, err := os.ReadFile("tests.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Stdin, Stdout string
		Exit          int
		Error         string
	}
	if err = json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		var out bytes.Buffer
		err := report(strings.NewReader(c.Stdin), &out)
		if (err == nil) != (c.Exit == 0) || out.String() != c.Stdout || (c.Error != "" && (err == nil || !strings.Contains(err.Error(), c.Error))) {
			t.Errorf("input %q: output %q, error %v", c.Stdin, out.String(), err)
		}
	}
}
