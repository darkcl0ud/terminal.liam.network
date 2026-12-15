package validation

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// articleIDAtTime derives the id the API would assign to an article published
// at the given time, mirroring the production scheme: id = 1e15 - unix.
func articleIDAtTime(t time.Time) string {
	id := int64(1000000000000000) - t.Unix()
	return strconv.FormatInt(id, 10)
}

func TestValidateArticleIDAcceptsRealIDs(t *testing.T) {
	cases := []struct {
		name string
		id   string
	}{
		{"example from docs", "999998224102000"},
		{"published yesterday", articleIDAtTime(time.Now().Add(-24 * time.Hour))},
		{"scheduled next week", articleIDAtTime(time.Now().Add(7 * 24 * time.Hour))},
		{"ten years ago", articleIDAtTime(time.Now().Add(-10 * 365 * 24 * time.Hour).Add(-1))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateArticleID(tc.id); err != nil {
				t.Errorf("expected %q to be valid, got: %v", tc.id, err)
			}
		})
	}
}

func TestValidateArticleIDRejectsMalformedIDs(t *testing.T) {
	valid := articleIDAtTime(time.Now())
	cases := []struct {
		name string
		id   string
	}{
		{"empty", ""},
		{"traversal fragment", "../../etc/passwd"},
		{"encoded traversal", "%2e%2e%2f"},
		{"plus sign", "+" + valid},
		{"minus sign", "-" + valid},
		{"leading zeros", "0" + valid},
		{"whitespace", " " + valid + " "},
		{"newline", valid + "\n"},
		{"query injection", valid + "?max=1"},
		{"slash appended", valid + "/x"},
		{"colon port trick", valid + ":8080"},
		{"hex digits", "0x12345"},
		{"scientific notation", "1e15"},
		{"float", valid + ".5"},
		{"too long", strings.Repeat("9", 16)},
		{"zero", "0"},
		{"negative numeric", "-999998224102000"},
		{"far past epoch", "1"},
		{"future beyond window", articleIDAtTime(time.Now().Add(11 * 365 * 24 * time.Hour))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateArticleID(tc.id); err == nil {
				t.Errorf("expected %q to be rejected, but was accepted", tc.id)
			}
		})
	}
}
