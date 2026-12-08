package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/rodaine/table"
	"github.com/spf13/cobra"
)

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Load (and on first run download) the config only for commands that need
	// it, so --help and --version stay offline.
	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		loadConfigFiles()
	}

	rootCmd.Flags().BoolP("version", "v", false, "Prints the version")

	rootCmd.AddCommand(updateLocalConfigurationWithRemote)

	rootCmd.AddCommand(cleanDependencies)
	cleanDependencies.Flags().BoolVarP(&skipConfirmation, "yes", "y", false, "Do not ask for confirmation before removing the dependencies")
	cleanDependencies.Flags().BoolVarP(&isDryRun, "dry-run", "", false, "List the directories that would be deleted, without deleting anything")

	rootCmd.AddCommand(updateLocalConfig)

	updateLocalConfig.Flags().StringVar(&enumValue, "action", "", fmt.Sprintf("Specify the action (%v)", allowedValuesInLocalUpdate))
	updateLocalConfig.MarkFlagRequired("action")

}

func cleanupDir(dir string, keepTheFile bool, filesToRemove, skipped *[]string) {
	for dependencyFolder, enabled := range config.Deps {
		if !enabled {
			continue
		}

		folderPath := filepath.Join(dir, filepath.FromSlash(dependencyFolder))

		info, err := os.Lstat(folderPath)
		// Only remove real directories: never a file that happens to share the
		// name (e.g. a "build" script, or "BUILD" on case-insensitive filesystems)
		// and never follow a symlink.
		if err != nil || !info.IsDir() {
			continue
		}

		// A folder with files committed to git is source, not a disposable
		// dependency folder (e.g. a committed vendor/ or a monorepo packages/).
		if isTrackedByGit(folderPath) {
			*skipped = append(*skipped, folderPath)
			continue
		}

		if !keepTheFile {
			size, _ := getDirSize(folderPath)
			if err := os.RemoveAll(folderPath); err != nil {
				fmt.Fprintf(os.Stderr, "\nFailed to remove %s: %v\n", folderPath, err)
				continue
			}
			totalFreedSpace += size
		}

		*filesToRemove = append(*filesToRemove, folderPath)
	}
}

var gitPath, _ = exec.LookPath("git")

// isTrackedByGit reports whether the directory contains any file tracked by
// git. If git is unavailable or the folder is not in a repository it returns false.
func isTrackedByGit(dir string) bool {
	if gitPath == "" {
		return false
	}
	out, err := exec.Command(gitPath, "-C", dir, "ls-files", "--", ".").Output()
	return err == nil && len(out) > 0
}

func cleanDir(dir string) {
	totalFreedSpace = 0
	dirsToClean := findAllChildDirs(dir)
	dirsToCleanCount := len(dirsToClean)

	if dirsToCleanCount <= 0 {
		exitWithMessage("Nothing to clean...")
	}

	message := "Cleaning Dirs..."
	if isDryRun {
		message = "Scanning dirs..."
	}

	var filesToRemove, skipped []string

	bar := GenerateProgressBar(dirsToCleanCount, message)
	for _, d := range dirsToClean {
		cleanupDir(d, isDryRun, &filesToRemove, &skipped)
		bar.Add(1)
	}
	bar.Close()
	fmt.Println()

	if len(skipped) > 0 {
		fmt.Println("\nSkipped (contains files tracked by git):")
		for _, f := range skipped {
			fmt.Println("  " + f)
		}
	}

	if len(filesToRemove) <= 0 {
		exitWithMessage("Nothing to clean")
	}

	if !isDryRun {
		fmt.Printf("\nTotal space freed: %s\n", formatBytes(totalFreedSpace))
		return
	}

	// Dry run: report only, never delete.
	headerFmt := color.New(color.FgGreen, color.Underline).SprintfFunc()
	columnFmt := color.New(color.FgYellow).SprintfFunc()

	tbl := table.New("FilePath", "Size")
	tbl.WithHeaderFormatter(headerFmt).WithFirstColumnFormatter(columnFmt)

	var totalSize int64
	for _, f := range filesToRemove {
		size, _ := getDirSize(f)
		totalSize += size
		tbl.AddRow(f, formatBytes(size))
	}

	fmt.Println()
	tbl.Print()
	fmt.Printf("\n%d directories would be removed, freeing %s. Nothing was deleted (dry run).\n", len(filesToRemove), formatBytes(totalSize))
}

func updateLocalConfigurationWithRemoteConfig() error {
	return downloadConfigFile(config.RemoteConfigURL, generateConfigPaths())
}

func updateValuesInLocalConfig(args []string) {
	configKey, key := args[0], args[1]

	var target map[string]bool
	switch configKey {
	case "deps":
		target = config.Deps
	case "ignore":
		target = config.Ignore
	default:
		printError(fmt.Sprintf("unknown config key %q, expected \"deps\" or \"ignore\"", configKey))
	}

	switch enumValue {
	case "add":
		target[key] = true
	case "remove":
		if !target[key] {
			exitWithMessage(fmt.Sprintf("%q is not in %s, nothing to remove.", key, configKey))
		}
		// Keep the key as false (instead of deleting it) so that a later
		// update:config does not add it back from the remote config.
		target[key] = false
	default:
		printError(fmt.Sprintf("invalid action %q, expected one of %v", enumValue, allowedValuesInLocalUpdate))
	}

	configFilePath := generateConfigPaths()

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		printError("Failed to encode config: " + err.Error())
	}

	if err := os.WriteFile(configFilePath, append(data, '\n'), 0o644); err != nil {
		printError("Failed to save config file: " + err.Error())
	}

	fmt.Printf("Config updated: %s %q in %s.\n", enumValue, key, configKey)
}
