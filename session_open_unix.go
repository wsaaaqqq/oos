//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

// openSessionCmd suspends the TUI and runs `opencode -s <id>` in the current
// terminal. The oos list comes back when opencode exits.
func openSessionCmd(s Session) tea.Cmd {
	bin, err := exec.LookPath("opencode")
	if err != nil {
		return func() tea.Msg { return sessionOpenMsg{err: fmt.Errorf("opencode not found: %w", err)} }
	}
	cmd := exec.Command(bin, "-s", s.ID)
	cmd.Dir = s.Directory
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return sessionOpenMsg{err: err}
	})
}

func startSessionTabWithServer(s Session, port int, username, password string) error {
	bin, err := exec.LookPath("opencode")
	if err != nil {
		return fmt.Errorf("opencode not found: %w", err)
	}
	args := []string{"-s", s.ID, "--hostname", "127.0.0.1", "--port", fmt.Sprint(port)}
	cmd := exec.Command(bin, args...)
	cmd.Dir = s.Directory
	cmd.Env = replaceEnv(os.Environ(), map[string]string{
		"OPENCODE_SERVER_USERNAME": username,
		"OPENCODE_SERVER_PASSWORD": password,
	})
	return cmd.Start()
}

// monitorCmd suspends the TUI and runs the live monitor in the current
// terminal; quitting the monitor returns to the oos list.
func monitorCmd(sessionID string) tea.Cmd {
	self, err := os.Executable()
	if err != nil {
		return func() tea.Msg { return monitorOpenMsg{err: fmt.Errorf("get self path: %w", err)} }
	}
	args := []string{"-m"}
	if sessionID != "" {
		args = append(args, sessionID)
	}
	cmd := exec.Command(self, args...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return monitorOpenMsg{err: err}
	})
}
