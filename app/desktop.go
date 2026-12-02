package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func openURL(path string) error {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		if strings.HasPrefix(path, "http://127.0.0.1:39173/") {
			c = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", path)
		} else {
			c = exec.Command("explorer.exe", path)
		}
	} else {
		c = exec.Command("xdg-open", path)
	}
	configureChild(c)
	return c.Run()
}
func pickFolder(ctx context.Context, folder string) (string, error) {
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		c = exec.CommandContext(ctx, exe, "--choose-folder", strings.TrimSpace(folder))
	} else {
		if _, err := exec.LookPath("zenity"); err == nil {
			c = exec.CommandContext(ctx, "zenity", "--file-selection", "--directory", "--title=Choose a folder")
		} else {
			return "", fmt.Errorf("Enter the folder path in the app")
		}
	}
	output, err := c.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if len(output) == 0 && runtime.GOOS != "windows" {
			return "", nil
		}
		return "", fmt.Errorf("Folder picker failed: %v %s", err, chars(string(output), 250))
	}
	return strings.TrimSpace(string(output)), nil
}
func showError(err error) {
	fmt.Fprintln(os.Stderr, err)
	if runtime.GOOS == "windows" {
		c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
			`Add-Type -AssemblyName System.Windows.Forms; [void][System.Windows.Forms.MessageBox]::Show($env:RENAMER_START_ERROR, 'Local File Renamer')`)
		c.Env = append(os.Environ(), "RENAMER_START_ERROR="+err.Error())
		configureChild(c)
		_ = c.Run()
	}
}
