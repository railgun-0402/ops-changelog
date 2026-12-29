package cmd

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestParseSince(t *testing.T) {
	for _, tt := range []struct {
		input string
		age   time.Duration
	}{
		{"1h30m", 90 * time.Minute},
		{"24h", 24 * time.Hour},
		{"7d", 7 * 24 * time.Hour},
		{"30d", 30 * 24 * time.Hour},
	} {
		t.Run(tt.input, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				want := time.Now().UTC().Add(-tt.age)
				got, err := parseSince(tt.input)
				if err != nil {
					t.Fatal(err)
				}
				if !got.Equal(want) || got.Location() != time.UTC {
					t.Errorf("parseSince(%q) = %v, want %v", tt.input, got, want)
				}
			})
		})
	}
	for _, input := range []string{"", "7", "1.5d", "days", "2w"} {
		if _, err := parseSince(input); err == nil {
			t.Errorf("parseSince(%q) succeeded, want error", input)
		}
	}
}

func TestSplitRepo(t *testing.T) {
	for _, tt := range []struct {
		input, owner, name string
		wantErr            bool
	}{
		{"myorg/my-repo", "myorg", "my-repo", false},
		{"repo", "", "", true},
		{"/repo", "", "", true},
		{"owner/", "", "", true},
		{"", "", "", true},
	} {
		owner, name, err := splitRepo(tt.input)
		if (err != nil) != tt.wantErr || owner != tt.owner || name != tt.name {
			t.Errorf("splitRepo(%q) = (%q, %q, %v), want (%q, %q), error: %t",
				tt.input, owner, name, err, tt.owner, tt.name, tt.wantErr)
		}
	}
}
