package main

import (
	"strings"
	"testing"
)

func TestCheckVersion(t *testing.T) {
	for _, tc := range []struct{ name, tag, manifest, wantError string }{
		{"initial", "v0.1.0", `version = "0.1.0"`, ""},
		{"top level", "v12.0.34", `version = '12.0.34' # release
min_herdr_version = "0.9.5"
[[actions]]
version = "other"`, ""},
		{"mismatch", "v1.0.0", `version = "1.0.1"`, "v1.0.1"},
		{"nested only", "v1.0.0", `[plugin]
version = "1.0.0"`, "top-level"},
		{"wrong type", "v1.0.0", "version = 1", "top-level"},
		{"empty", "v1.0.0", `version = ""`, "top-level"},
		{"invalid TOML", "v1.0.0", `version = "`, "invalid"},
		{"missing prefix", "1.0.0", `version = "1.0.0"`, "vX.Y.Z"},
		{"missing patch", "v1.2", `version = "1.2"`, "vX.Y.Z"},
		{"leading zero", "v1.02.3", `version = "1.02.3"`, "vX.Y.Z"},
		{"prerelease", "v1.2.3-rc.1", `version = "1.2.3-rc.1"`, "vX.Y.Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkVersion(tc.tag, []byte(tc.manifest))
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("want error containing %q, got %v", tc.wantError, err)
			}
		})
	}
}
