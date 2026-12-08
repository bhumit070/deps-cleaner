package cmd

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/schollz/progressbar/v3"
)

//go:embed config/config.json
var defaultConfigJSON []byte

func findAllChildDirs(rootDir string) []string {
	var dirs []string

	if !checkReadAndWriteAccess(rootDir) {
		printError("Read & Write access is not available at " + rootDir)
	}

	err := filepath.Walk(rootDir, func(fsPath string, info os.FileInfo, err error) error {
		if info == nil {
			return nil
		}

		// Only directories are interesting. Returning fs.SkipDir for a file
		// would skip all of its remaining siblings, so never do that.
		if !info.IsDir() {
			return nil
		}

		if err != nil {
			// Unreadable directory: skip it instead of aborting the whole walk.
			return fs.SkipDir
		}

		if fsPath != rootDir {
			name := info.Name()
			if config.Ignore[name] || config.Deps[name] || config.Ignore[fsPath] {
				return fs.SkipDir
			}
		}

		if !checkReadAndWriteAccess(fsPath) {
			return fs.SkipDir
		}

		dirs = append(dirs, fsPath)
		return nil
	})

	if err != nil {
		printError(err.Error())
	}

	return dirs
}

// validatePath returns the (resolved) path and whether it is valid.
// With checkExistenceOnly, a missing path is reported as invalid instead of
// exiting. With checkDirOnly, the path must be a directory.
func validatePath(filePath string, checkExistenceOnly bool, checkDirOnly bool) (string, bool) {
	if checkDirOnly && filePath == "." {
		dirPath, err := os.Getwd()
		if err != nil {
			printError(err.Error())
		}
		filePath = dirPath
	}

	stats, err := os.Stat(filePath)
	if err != nil {
		if checkExistenceOnly && os.IsNotExist(err) {
			return filePath, false
		}
		printError(err.Error())
	}

	if checkDirOnly && !stats.IsDir() {
		return filePath, false
	}

	return filePath, true
}

// printError prints the message and exits with a non-zero status.
func printError(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

// exitWithMessage prints an informational message and exits successfully.
func exitWithMessage(message string) {
	fmt.Println(message)
	os.Exit(0)
}

func promptForConfirmation(label string) {
	prompt := promptui.Prompt{
		Label:     label,
		IsConfirm: true,
	}

	if _, err := prompt.Run(); err != nil {
		if errors.Is(err, promptui.ErrAbort) || errors.Is(err, promptui.ErrInterrupt) {
			exitWithMessage("Aborted.")
		}
		printError(err.Error())
	}
}

func generateConfigPaths() string {
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		printError(err.Error())
	}

	configFolder := filepath.Join(userHomeDir, ".config", "deps-cleaner")

	if _, isValid := validatePath(configFolder, true, true); !isValid {
		if err := os.MkdirAll(configFolder, os.ModePerm); err != nil {
			printError(err.Error())
		}
	}

	return filepath.Join(configFolder, "config.json")
}

func loadConfigFiles() {
	configFilePath := generateConfigPaths()

	if _, isValid := validatePath(configFilePath, true, false); !isValid {
		if err := downloadConfigFile(remoteConfigURL, configFilePath); err != nil {
			// Offline or remote unavailable: fall back to the bundled defaults.
			if err := os.WriteFile(configFilePath, defaultConfigJSON, 0o644); err != nil {
				printError("Failed to write default config: " + err.Error())
			}
		}
	}

	data, err := os.ReadFile(configFilePath)
	if err != nil {
		printError(err.Error())
	}

	if err := json.Unmarshal(data, &config); err != nil {
		printError("Invalid config file " + configFilePath + ": " + err.Error())
	}

	if config.Deps == nil {
		config.Deps = map[string]bool{}
	}
	if config.Ignore == nil {
		config.Ignore = map[string]bool{}
	}
	if config.RemoteConfigURL == "" {
		config.RemoteConfigURL = remoteConfigURL
	}
}

func downloadConfigFile(url, filePath string) error {
	existingData := make(map[string]interface{})
	if data, err := os.ReadFile(filePath); err == nil {
		if err := json.Unmarshal(data, &existingData); err != nil {
			return fmt.Errorf("failed to decode existing JSON: %v", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to read existing file: %v", err)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("failed to make GET request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download file: status code %d", resp.StatusCode)
	}

	newData := make(map[string]interface{})
	if err := json.NewDecoder(resp.Body).Decode(&newData); err != nil {
		return fmt.Errorf("failed to decode new JSON: %v", err)
	}

	mergeMaps(existingData, newData)

	if _, exists := existingData["remoteConfigURL"]; !exists {
		existingData["remoteConfigURL"] = remoteConfigURL
	}

	merged, err := json.MarshalIndent(existingData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode merged JSON: %v", err)
	}

	if err := os.WriteFile(filePath, append(merged, '\n'), 0o644); err != nil {
		return fmt.Errorf("failed to write merged JSON to file: %v", err)
	}

	return nil
}

// mergeMaps merges remote config (src) into local config (dest). New keys are
// added, but values the user already has are kept, so local customisations
// survive an update. The exception is an explicit false in the remote config:
// that retracts an unsafe default and always wins.
func mergeMaps(dest, src map[string]interface{}) {
	for key, srcValue := range src {
		if srcMap, ok := srcValue.(map[string]interface{}); ok {
			if destValue, ok := dest[key].(map[string]interface{}); ok {
				mergeMaps(destValue, srcMap)
			} else {
				dest[key] = srcMap
			}
			continue
		}

		if b, ok := srcValue.(bool); ok && !b {
			dest[key] = false
			continue
		}

		if _, exists := dest[key]; !exists {
			dest[key] = srcValue
		}
	}
}

func GenerateProgressBar(max int, message string) *progressbar.ProgressBar {
	return progressbar.NewOptions(max,
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionSetWidth(30),
		progressbar.OptionSetDescription(message),
		progressbar.OptionSetPredictTime(false),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "[green]=[reset]",
			SaucerHead:    "[green]>[reset]",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}))
}

func getDirSize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// checkReadAndWriteAccess reports whether the directory can be listed and
// written to. It probes with a uniquely named temp file so it can never
// clobber a user's own file.
func checkReadAndWriteAccess(folderPath string) bool {
	f, err := os.Open(folderPath)
	if err != nil {
		return false
	}
	f.Close()

	tmp, err := os.CreateTemp(folderPath, ".deps-cleaner-*")
	if err != nil {
		return false
	}
	name := tmp.Name()
	tmp.Close()

	return os.Remove(name) == nil
}
