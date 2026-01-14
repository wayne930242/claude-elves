package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	colorRed    = "\033[0;31m"
	colorGreen  = "\033[0;32m"
	colorYellow = "\033[1;33m"
	colorCyan   = "\033[0;36m"
	colorReset  = "\033[0m"
)

func main() {
	var (
		checkOnly  = flag.Bool("check", false, "Only check if OAuth token exists")
		setToken   = flag.String("set", "", "Manually set token (skip interactive setup)")
		container  = flag.String("container", "", "Container name or ID (for Docker deployments)")
		outputPath = flag.String("output", "", "Save token to file instead of setting env")
	)
	flag.Usage = usage
	flag.Parse()

	if *container != "" {
		os.Setenv("CLAUDE_ELVES_CONTAINER", *container)
	}

	if *checkOnly {
		if checkToken() {
			os.Exit(0)
		}
		os.Exit(1)
	}

	if *setToken != "" {
		if err := storeToken(*setToken, *outputPath); err != nil {
			errorMsg(err.Error())
			os.Exit(1)
		}
		return
	}

	if err := setupOAuth(); err != nil {
		errorMsg(err.Error())
		os.Exit(1)
	}
}

func usage() {
	fmt.Println(`Claude Elves OAuth Setup

Usage:
    oauth-setup [options]

Options:
    -check          Only check if OAuth token exists
    -set TOKEN      Manually set token (skip interactive setup)
    -container NAME Container name or ID (for Docker deployments)
    -output PATH    Save token to file instead of setting env

Description:
    This tool helps set up Claude Code OAuth authentication.

    Authentication modes:
    1. OAuth (default): Run 'claude setup-token' interactively
    2. API Key: Set ANTHROPIC_API_KEY environment variable

Environment Variables:
    CLAUDE_ELVES_CONTAINER  Container name to use (for Docker deployments)
    CLAUDE_CONFIG_PATH      Path to store OAuth config

Examples:
    # Interactive OAuth setup
    oauth-setup

    # Check existing token
    oauth-setup -check

    # Set token directly
    oauth-setup -set sk-ant-oat01-xxxxx

    # Save token to file
    oauth-setup -output /path/to/token.txt`)
}

func info(msg string)    { fmt.Printf("%sINFO: %s%s\n", colorGreen, msg, colorReset) }
func warn(msg string)    { fmt.Printf("%sWARN: %s%s\n", colorYellow, msg, colorReset) }
func errorMsg(msg string) { fmt.Fprintf(os.Stderr, "%sERROR: %s%s\n", colorRed, msg, colorReset) }
func header(msg string)  { fmt.Printf("%s%s%s\n", colorCyan, msg, colorReset) }

func detectContainer() (string, bool) {
	if container := os.Getenv("CLAUDE_ELVES_CONTAINER"); container != "" {
		return container, true
	}

	cmd := exec.Command("docker", "ps", "-q", "-f", "name=claude-elves")
	output, err := cmd.Output()
	if err != nil {
		return "", false
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) > 0 && lines[0] != "" {
		return lines[0], true
	}

	return "", false
}

func checkToken() bool {
	configPath := os.Getenv("CLAUDE_CONFIG_PATH")
	if configPath == "" {
		home, _ := os.UserHomeDir()
		configPath = filepath.Join(home, ".claude")
	}

	info("Checking for existing OAuth token...")

	credPath := filepath.Join(configPath, ".credentials.json")
	if _, err := os.Stat(credPath); err == nil {
		info(fmt.Sprintf("OAuth credentials found at %s", credPath))
		return true
	}

	if apiKey := os.Getenv("ANTHROPIC_API_KEY"); apiKey != "" {
		info("API key found in environment (AUTH_MODE=api_key)")
		return true
	}

	warn("No OAuth token or API key found")
	return false
}

func setupOAuth() error {
	header("========================================")
	header("  Claude Elves OAuth Setup")
	header("========================================")
	fmt.Println()

	if container, ok := detectContainer(); ok {
		info(fmt.Sprintf("Found container: %s", container))
		fmt.Println()
		warn("Running setup in container...")

		cmd := exec.Command("docker", "exec", "-it", container, "claude", "setup-token")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("container setup failed: %w", err)
		}
	} else {
		info("Running local OAuth setup...")

		cmd := exec.Command("claude", "setup-token")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("oauth setup failed: %w", err)
		}
	}

	fmt.Println()
	info("OAuth setup complete!")
	info("Restart the service to apply changes.")
	return nil
}

func storeToken(token, outputPath string) error {
	if !strings.HasPrefix(token, "sk-ant-") {
		return fmt.Errorf("invalid token format. Token should start with 'sk-ant-'")
	}

	if outputPath != "" {
		if err := os.WriteFile(outputPath, []byte(token), 0600); err != nil {
			return fmt.Errorf("failed to write token: %w", err)
		}
		info(fmt.Sprintf("Token saved to %s", outputPath))
		return nil
	}

	info(fmt.Sprintf("Token: %s...", token[:20]))
	fmt.Println()
	fmt.Println("To use this token, set the environment variable:")
	fmt.Printf("  export ANTHROPIC_API_KEY='%s'\n", token)
	fmt.Println("  export AUTH_MODE='api_key'")

	return nil
}

// PromptForToken prompts user to input token interactively
func PromptForToken() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Paste token: ")
	token, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(token), nil
}
