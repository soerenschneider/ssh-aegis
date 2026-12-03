package main

import (
	"context"
	"errors"
	"log/slog"
	"os/exec"
	"strings"
	"time"
)

const wgCommandTimeout = 10 * time.Second

type TunnelStatus int

const (
	Unknown TunnelStatus = iota
	Up      TunnelStatus = iota
	Down    TunnelStatus = iota
)

func (s TunnelStatus) String() string {
	switch s {
	case Up:
		return "up"
	case Down:
		return "down"
	case Unknown:
		return "unknown"
	}
	return "unknown"
}

type WgStatus struct {
	interfaceName string
}

// GetStatus returns Up if the wireguard interface exists, Down if `wg` reports an error for it (e.g. the
// interface does not exist) and Unknown if `wg` could not be run at all or timed out. Distinguishing the
// latter is important: a missing binary or a hanging command must not be mistaken for a down tunnel, as
// that would expose SSH publicly.
func (w *WgStatus) GetStatus() TunnelStatus {
	ctx, cancel := context.WithTimeout(context.Background(), wgCommandTimeout)
	defer cancel()

	//nolint G204
	cmd := exec.CommandContext(ctx, "wg", "show", w.interfaceName)
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			slog.Warn("timed out waiting for wg", "interface", w.interfaceName)
			return Unknown
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			slog.Debug("wg reported an error, assuming tunnel is down", "interface", w.interfaceName, "stderr", strings.TrimSpace(string(exitErr.Stderr)))
			return Down
		}
		slog.Error("could not run wg", "err", err)
		return Unknown
	}

	if strings.TrimSpace(string(output)) != "" {
		return Up
	}

	return Down
}
