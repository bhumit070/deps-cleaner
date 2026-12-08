package cmd

// version can be set at build time:
//
//	go build -ldflags "-X github.com/bhumit070/deps-cleaner/cmd.version=1.2.3"
// Release builds set it from the git tag (see .github/workflows/release.yml).
var version = "dev"

var remoteConfigURL string = "https://raw.githubusercontent.com/bhumit070/deps-cleaner/refs/heads/main/cmd/config/config.json"

var skipConfirmation bool = false
var isDryRun bool = false

type Config struct {
	Deps            map[string]bool `json:"deps"`
	Ignore          map[string]bool `json:"ignore"`
	RemoteConfigURL string          `json:"remoteConfigURL"`
}

var config Config

var enumValue string
var allowedValuesInLocalUpdate = []string{"add", "remove"}

var totalFreedSpace int64
