// Command check-release checks a release tag against the plugin manifest.
package main

import (
	"fmt"
	"os"
	"regexp"

	"github.com/pelletier/go-toml/v2"
)

const manifest = "herdr-plugin.toml"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/check-release vX.Y.Z")
		os.Exit(2)
	}
	tag := os.Args[1]
	data, err := os.ReadFile(manifest)
	if err == nil {
		err = checkVersion(tag, data)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot release %q: %v\n", tag, err)
		os.Exit(1)
	}
	fmt.Printf("%s matches %s\n", tag, manifest)
}

func checkVersion(tag string, data []byte) error {
	var plugin map[string]any
	if err := toml.Unmarshal(data, &plugin); err != nil {
		return fmt.Errorf("invalid %s: %w", manifest, err)
	}
	version, ok := plugin["version"].(string)
	if !ok || version == "" {
		return fmt.Errorf("%s requires a top-level version string", manifest)
	}
	if !regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`).MatchString(tag) {
		return fmt.Errorf("expected a stable vX.Y.Z tag without leading zeros")
	}
	if tag != "v"+version {
		return fmt.Errorf("%s version %q requires tag %q", manifest, version, "v"+version)
	}
	return nil
}
