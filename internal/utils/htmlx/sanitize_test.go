package htmlx

import (
	"strings"
	"testing"
)

func TestSanitizeRemovesScriptsAndEventHandlers(t *testing.T) {
	input := `<p onclick="alert(1)">hello<script>alert(1)</script><img src="x" onerror="alert(1)"></p>`
	got := Sanitize(input)
	for _, bad := range []string{"<script", "onclick", "onerror"} {
		if strings.Contains(strings.ToLower(got), bad) {
			t.Fatalf("sanitized output still contains %q: %s", bad, got)
		}
	}
	if !strings.Contains(got, "hello") {
		t.Fatalf("text content lost: %s", got)
	}
}

func TestSanitizeRejectsJavaScriptURL(t *testing.T) {
	got := Sanitize(`<a href="javascript:alert(1)">click</a>`)
	if strings.Contains(strings.ToLower(got), "javascript:") {
		t.Fatalf("dangerous URL survived: %s", got)
	}
}

func TestSanitizeKeepsSafeFormatting(t *testing.T) {
	got := Sanitize(`<p><strong>hello</strong> <a href="https://example.com" target="_blank">link</a></p>`)
	if !strings.Contains(got, "<strong>hello</strong>") || !strings.Contains(got, "noopener noreferrer") {
		t.Fatalf("safe markup lost: %s", got)
	}
}
