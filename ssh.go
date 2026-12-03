package main

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
)

const (
	listenAddressKeyword = "ListenAddress"
)

type ConfigWrapper interface {
	GetConfig() ([]string, error)
	WriteConfig(data []string) error
}

type TunnelStatusSource interface {
	GetStatus() TunnelStatus
}

type ServiceReloader interface {
	RestartSsh() error
	UnitExists() error
}

type SshAegis struct {
	configWrapper      ConfigWrapper
	tunnelStatusSource TunnelStatusSource
	serviceProvider    ServiceReloader

	addressConfiguration map[TunnelStatus][]string
	oldStatus            TunnelStatus
	statusInitialized    bool

	// restartPending is set if the config has been changed but sshd has not been restarted successfully yet
	restartPending bool
}

func NewSshAegis(configWrapper ConfigWrapper, tunnelStatusSource TunnelStatusSource, serviceProvider ServiceReloader, options *SshAegisConfig) (*SshAegis, error) {
	if configWrapper == nil {
		return nil, errors.New("no ssh config wrapper provided")
	}

	if tunnelStatusSource == nil {
		return nil, errors.New("no tunnel status source provided")
	}

	if serviceProvider == nil {
		return nil, errors.New("no service provider provided")
	}

	if options == nil {
		return nil, errors.New("nil options provided")
	}

	return &SshAegis{
		configWrapper:      configWrapper,
		tunnelStatusSource: tunnelStatusSource,
		serviceProvider:    serviceProvider,
		oldStatus:          Unknown,
		addressConfiguration: map[TunnelStatus][]string{
			Up:      options.ListenAddressesUp,
			Down:    options.ListenAddressesDown,
			Unknown: options.ListenAddressesUnknown,
		},
	}, nil
}

// Check determines the tunnel status and reconciles the sshd config with it. Reconciliation happens on every
// invocation, not only on status changes, so failed attempts are retried and manual drift is corrected.
func (s *SshAegis) Check() {
	status := s.tunnelStatusSource.GetStatus()
	metrics.Status = status

	if !s.statusInitialized || s.oldStatus != status {
		slog.Info("Status changed", "from", s.oldStatus, "to", status)
		s.oldStatus = status
		s.statusInitialized = true
		metrics.LastStatusChange = time.Now().Unix()
	}

	if err := s.reconcile(status); err != nil {
		slog.Error("could not reconcile sshd config", "status", status, "err", err)
	}
}

func (s *SshAegis) reconcile(status TunnelStatus) error {
	if status == Unknown && len(s.addressConfiguration[Unknown]) == 0 {
		slog.Debug("Ignoring status 'unknown'")
		return s.restartIfPending()
	}

	wanted := s.addressConfiguration[status]
	current, err := s.configWrapper.GetConfig()
	if err != nil {
		metrics.ConfigReadErrors++
		return fmt.Errorf("could not read sshd config: %w", err)
	}

	if listenAddressesMatch(current, wanted) {
		slog.Debug("No updates needed")
		return s.restartIfPending()
	}

	slog.Info("Updating ListenAddress configuration", "addresses", wanted)
	if err := s.configWrapper.WriteConfig(replaceListenAddresses(current, wanted)); err != nil {
		if errors.Is(err, ErrConfigValidation) {
			metrics.ConfigValidationErrors++
		} else {
			metrics.ConfigWriteErrors++
		}
		return fmt.Errorf("could not write sshd config: %w", err)
	}

	s.restartPending = true
	restartErr := s.restartIfPending()
	if restartErr == nil {
		return nil
	}

	// sshd did not come up with the new config, e.g. because it can not bind to the wanted address (yet).
	// Restore the previous config to not lock ourselves out. The change is retried on the next check.
	slog.Warn("Restarting sshd with new config failed, rolling back", "err", restartErr)
	metrics.Rollbacks++
	if err := s.configWrapper.WriteConfig(current); err != nil {
		metrics.ConfigWriteErrors++
		return fmt.Errorf("restart failed (%w) and rolling back config failed: %w", restartErr, err)
	}
	if err := s.restartIfPending(); err != nil {
		return fmt.Errorf("restart failed (%w) and restart after rollback failed: %w", restartErr, err)
	}
	return fmt.Errorf("restart failed, rolled back to previous config: %w", restartErr)
}

func (s *SshAegis) restartIfPending() error {
	if !s.restartPending {
		return nil
	}

	slog.Info("Restarting sshd")
	if err := s.serviceProvider.RestartSsh(); err != nil {
		metrics.RestartSshErrors++
		return err
	}

	s.restartPending = false
	return nil
}

// parseListenAddress checks whether the line is a ListenAddress directive and returns its address. Like
// sshd, the keyword is matched case-insensitively, may be indented and may be separated by whitespace or '='.
func parseListenAddress(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) <= len(listenAddressKeyword) || !strings.EqualFold(trimmed[:len(listenAddressKeyword)], listenAddressKeyword) {
		return "", false
	}

	rest := trimmed[len(listenAddressKeyword):]
	if !strings.ContainsRune(" \t=", rune(rest[0])) {
		return "", false
	}

	rest = strings.TrimLeft(rest, " \t")
	rest = strings.TrimPrefix(rest, "=")
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return "", true
	}
	return fields[0], true
}

func getConfiguredListenAddresses(data []string) []string {
	var addresses []string
	for _, line := range data {
		if addr, ok := parseListenAddress(line); ok {
			addresses = append(addresses, addr)
		}
	}

	return addresses
}

func getListenAddressIndices(lines []string) []int {
	var indices []int
	for i, line := range lines {
		if _, ok := parseListenAddress(line); ok {
			indices = append(indices, i)
		}
	}

	return indices
}

// listenAddressesMatch returns true if the config contains exactly the wanted addresses, regardless of order.
func listenAddressesMatch(lines []string, wanted []string) bool {
	configured := slices.Sorted(slices.Values(getConfiguredListenAddresses(lines)))
	want := slices.Sorted(slices.Values(wanted))
	return slices.Equal(configured, want)
}

// replaceListenAddresses removes all ListenAddress directives and inserts the wanted ones at the position of
// the first removed directive, or at the beginning of the config if there was none. The input is not modified.
func replaceListenAddresses(lines []string, wanted []string) []string {
	indices := getListenAddressIndices(lines)

	result := make([]string, 0, len(lines)-len(indices)+len(wanted))
	for i, line := range lines {
		if !slices.Contains(indices, i) {
			result = append(result, line)
		}
	}

	insertBlock := make([]string, len(wanted))
	for idx, addr := range wanted {
		insertBlock[idx] = fmt.Sprintf("%s %s", listenAddressKeyword, addr)
	}

	insertAt := 0
	if len(indices) > 0 {
		insertAt = indices[0]
	}
	return slices.Insert(result, insertAt, insertBlock...)
}
