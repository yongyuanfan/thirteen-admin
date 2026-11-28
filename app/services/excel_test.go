package services

import "testing"

func TestCSVSafe(t *testing.T) {
	cases := map[string]string{
		"normal":      "normal",
		"=1+1":        "'=1+1",
		"+SUM(A1:A2)": "'+SUM(A1:A2)",
		"-2+3":        "'-2+3",
		"@cmd":        "'@cmd",
		"  =trimmed":  "'  =trimmed",
	}
	for in, want := range cases {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q) = %q, want %q", in, got, want)
		}
	}
}
