package main

import (
	"cmp"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultUnitName       = "sshd"
	systemctlQueryTimeout = 15 * time.Second
	// restarting sshd may take a while, e.g. when systemd waits for the old process to stop
	systemctlRestartTimeout = 90 * time.Second
)

type Systemd struct {
	unitName string
}

func (w *Systemd) unit() string {
	return cmp.Or(w.unitName, defaultUnitName)
}

// UnitExists checks whether systemd knows the unit. Contrary to `systemctl status`, this does not fail if
// the unit exists but is currently inactive.
func (w *Systemd) UnitExists() error {
	out, err := runSystemctl(systemctlQueryTimeout, "show", "--property=LoadState", "--value", "--", w.unit())
	if err != nil {
		return err
	}

	if state := strings.TrimSpace(out); state != "loaded" {
		return fmt.Errorf("unit %q has load state %q", w.unit(), state)
	}
	return nil
}

// RestartSsh restarts the unit and verifies it is active afterwards.
func (w *Systemd) RestartSsh() error {
	if _, err := runSystemctl(systemctlRestartTimeout, "restart", "--", w.unit()); err != nil {
		return err
	}

	if _, err := runSystemctl(systemctlQueryTimeout, "is-active", "--quiet", "--", w.unit()); err != nil {
		return fmt.Errorf("unit %q is not active after restart: %w", w.unit(), err)
	}

	return nil
}

func runSystemctl(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	//nolint G204
	out, err := exec.CommandContext(ctx, "systemctl", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("systemctl %s failed: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
