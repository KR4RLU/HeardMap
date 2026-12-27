package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

var window *exec.Cmd

// openWindow shows the page: in a window of its own when a Chromium-type
// browser is installed, otherwise in the default browser.
func openWindow(url string) bool {
	profile := filepath.Join(os.TempDir(), "HeardMap-window")
	if c, err := os.UserCacheDir(); err == nil {
		profile = filepath.Join(c, appName, "window")
	}
	args := []string{"--app=" + url, "--user-data-dir=" + profile, "--window-size=1280,860",
		"--no-first-run", "--no-default-browser-check", "--disable-background-networking", "--disable-sync",
		"--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows"}
	for _, exe := range chromiums() {
		cmd := exec.Command(exe, args...)
		if cmd.Start() == nil {
			window = cmd
			return true
		}
	}
	return openBrowser(url)
}

// openBrowser opens a page in the user's default browser.
func openBrowser(url string) bool {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("/usr/bin/open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Run() == nil
}

// isLookupCall accepts what a QRZ.com look-up needs: a plain call sign.
func isLookupCall(c string) bool {
	if len(c) < 3 || len(c) > 12 {
		return false
	}
	digit, letter := false, false
	for _, r := range c {
		switch {
		case r >= '0' && r <= '9':
			digit = true
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z':
			letter = true
		default:
			return false
		}
	}
	return digit && letter
}

func closeWindow() {
	if window != nil && window.Process != nil {
		window.Process.Kill()
	}
}

func chromiums() []string {
	var found []string
	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		for _, a := range []string{"Google Chrome.app/Contents/MacOS/Google Chrome", "Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"Brave Browser.app/Contents/MacOS/Brave Browser", "Chromium.app/Contents/MacOS/Chromium"} {
			for _, dir := range []string{"/Applications", filepath.Join(home, "Applications")} {
				if p := filepath.Join(dir, a); exists(p) {
					found = append(found, p)
				}
			}
		}
	case "windows":
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
			for _, a := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
				if d := os.Getenv(env); d != "" && exists(filepath.Join(d, a)) {
					found = append(found, filepath.Join(d, a))
				}
			}
		}
	default:
		if os.Geteuid() == 0 {
			return nil // they refuse to run as root
		}
		for _, n := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "microsoft-edge", "brave-browser"} {
			if p, err := exec.LookPath(n); err == nil {
				found = append(found, p)
			}
		}
	}
	return found
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }
