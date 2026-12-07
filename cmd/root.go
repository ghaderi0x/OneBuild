package cmd

import (
	"fmt"
	"os"
	"time"

	"onebuild/internal/selfupdate"
	"onebuild/internal/ui"
)

// Version is the running version. Release builds overwrite it with the git
// tag via -ldflags "-X onebuild/cmd.Version=1.2.3", so a tag and the binary
// can never disagree (which would make the updater offer the same update
// forever).
var Version = "1.0.1"

type updateResult struct {
	latest string
	newer  bool
}

// startUpdateCheck looks for a newer release in the background so the
// command itself is never delayed by a slow network.
func startUpdateCheck() <-chan updateResult {
	ch := make(chan updateResult, 1)
	go func() {
		latest, newer := selfupdate.CheckForUpdate(Version)
		ch <- updateResult{latest, newer}
	}()
	return ch
}

func Execute() {
	args := os.Args[1:]
	cmdName := ""
	if len(args) > 0 {
		cmdName = args[0]
	}

	// Every run (except update/version, which deal with versions themselves)
	// checks whether a newer release exists.
	var check <-chan updateResult
	switch cmdName {
	case "update", "version", "-v", "--version":
	default:
		check = startUpdateCheck()
	}
	notice := func(interactive bool) {
		if check == nil {
			return
		}
		select {
		case r := <-check:
			check = nil
			if !r.newer {
				return
			}
			fmt.Println()
			ui.Warn("A newer version of OneBuild is available: %s (you have v%s).", r.latest, Version)
			if interactive && ui.AskYesNo("Update now?", true) {
				runUpdate()
				fmt.Println()
				ui.Info("Please run your command again to use the new version.")
				os.Exit(0)
			}
			if !interactive {
				ui.Info("Run 'onebuild update' to update.")
			}
			fmt.Println()
		case <-time.After(2 * time.Second):
			// slow or offline: stay quiet
		}
	}

	if len(args) == 0 {
		ui.ClearScreen()
		ui.Banner()
		printHelp()
		notice(false)
		return
	}

	switch args[0] {
	case "build":
		ui.ClearScreen()
		ui.Banner()
		notice(true)
		runBuild()
	case "history":
		ui.ClearScreen()
		runHistory(args[1:])
		notice(false)
	case "auth":
		ui.ClearScreen()
		runAuth(args[1:])
		notice(false)
	case "logout":
		ui.ClearScreen()
		runAuth([]string{"logout"})
	case "ios-cert":
		ui.ClearScreen()
		runIOSCert(args[1:])
		notice(false)
	case "doctor":
		ui.ClearScreen()
		runDoctor()
		notice(false)
	case "update":
		ui.ClearScreen()
		runUpdate()
	case "version", "-v", "--version":
		fmt.Println("OneBuild v" + Version)
	case "help", "-h", "--help":
		ui.ClearScreen()
		ui.Banner()
		printHelp()
		notice(false)
	default:
		ui.Error("Unknown command: %s", args[0])
		printHelp()
		os.Exit(1)
	}
}

func runUpdate() {
	ui.Banner()
	ui.Step("Checking for updates")

	spinner := ui.NewSpinner()
	spinner.Start("Checking the latest release...")
	newVersion, err := selfupdate.PerformUpdate(Version)
	spinner.Stop()

	if err != nil {
		ui.Error("Update failed: %s", err.Error())
		ui.Info("You can always download the latest release yourself from:")
		ui.Info("https://github.com/ghaderi0x/onebuild/releases/latest")
		os.Exit(1)
	}

	if newVersion == "" || "v"+Version == newVersion || Version == newVersion {
		ui.Success("You're already on the latest version (v%s).", Version)
		return
	}

	ui.Success("Updated to %s. Run 'onebuild version' to confirm.", newVersion)
}

func printHelp() {
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  onebuild build            Start the interactive build wizard")
	fmt.Println("  onebuild history          Show past builds")
	fmt.Println("  onebuild auth login       Save a GitHub token for future runs")
	fmt.Println("  onebuild auth logout      Remove the saved GitHub token")
	fmt.Println("  onebuild logout           Shortcut for 'onebuild auth logout'")
	fmt.Println("  onebuild auth status      Show who is currently logged in")
	fmt.Println("  onebuild ios-cert csr     Generate an Apple certificate request (no Mac needed)")
	fmt.Println("  onebuild ios-cert package Package a downloaded certificate into a .p12")
	fmt.Println("  onebuild ios-cert encode  Base64-encode a file (e.g. a provisioning profile)")
	fmt.Println("  onebuild doctor           Check your local environment")
	fmt.Println("  onebuild update           Update OneBuild to the latest version")
	fmt.Println("  onebuild version          Print the version number")
	fmt.Println()
	fmt.Println("Repo & issues: https://github.com/ghaderi0x/onebuild")
	fmt.Println()
}
