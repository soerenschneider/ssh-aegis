package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"regexp"
	"slices"
)

const (
	configDefaultMetricsFile        = "/var/lib/node_exporter/ssh_aegis.prom"
	configDefaultSshServiceName     = "sshd"
	configDefaultWireguardInterface = "wg0"
	configDefaultSshdConfigFile     = "/etc/ssh/sshd_config"

	// linux limits interface names to IFNAMSIZ-1 characters
	maxInterfaceNameLength = 15
)

var (
	// names are passed as arguments to external commands, so only allow a conservative set of characters and
	// disallow a leading '-' to prevent them from being interpreted as flags
	validUnitName      = regexp.MustCompile(`^[A-Za-z0-9_@:.\\-]+$`)
	validInterfaceName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
)

type SshAegisConfig struct {
	ListenAddressesUp      []string `json:"up"`
	ListenAddressesDown    []string `json:"down"`
	ListenAddressesUnknown []string `json:"unknown,omitempty"`
	SshdConfigFile         string   `json:"sshd_config_file,omitempty"`
	WireguardInterface     string   `json:"wg,omitempty"`
	SshServiceName         string   `json:"ssh_service_name"`
	MetricsFile            string   `json:"metrics_file"`
}

func (c *SshAegisConfig) Validate() error { //nolint:cyclop
	if len(c.ListenAddressesUp) == 0 {
		return errors.New("no addresses configured for tunnel status 'up'")
	}

	if len(c.ListenAddressesDown) == 0 {
		return errors.New("no addresses configured for tunnel status 'down'")
	}

	if slices.Equal(slices.Sorted(slices.Values(c.ListenAddressesUp)), slices.Sorted(slices.Values(c.ListenAddressesDown))) {
		return errors.New("addresses for up and down are equal")
	}

	for status, addrs := range map[string][]string{"up": c.ListenAddressesUp, "down": c.ListenAddressesDown, "unknown": c.ListenAddressesUnknown} {
		if err := validateAddresses(addrs); err != nil {
			return fmt.Errorf("invalid addresses for status %q: %w", status, err)
		}
	}

	if slices.ContainsFunc(c.ListenAddressesUp, isUnspecifiedAddress) {
		slog.Warn("Addresses for status 'up' contain a wildcard address, ssh will be reachable on all interfaces while the tunnel is up")
	}

	info, err := os.Stat(c.SshdConfigFile)
	if err != nil {
		return fmt.Errorf("can not access sshd config file %q: %w", c.SshdConfigFile, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("sshd config file %q is not a regular file", c.SshdConfigFile)
	}

	if c.SshServiceName == "" {
		return errors.New("empty ssh service name provided")
	}

	if c.SshServiceName[0] == '-' || !validUnitName.MatchString(c.SshServiceName) {
		return fmt.Errorf("invalid ssh service name: %q", c.SshServiceName)
	}

	if c.WireguardInterface == "" {
		return errors.New("empty wg interface name provided")
	}

	if c.WireguardInterface[0] == '-' || len(c.WireguardInterface) > maxInterfaceNameLength || !validInterfaceName.MatchString(c.WireguardInterface) {
		return fmt.Errorf("invalid wg interface name: %q", c.WireguardInterface)
	}

	return nil
}

func validateAddresses(addrs []string) error {
	seen := make(map[string]struct{}, len(addrs))
	for _, addr := range addrs {
		if net.ParseIP(addr) == nil {
			return fmt.Errorf("invalid address supplied: %q", addr)
		}
		if _, dup := seen[addr]; dup {
			return fmt.Errorf("duplicate address supplied: %q", addr)
		}
		seen[addr] = struct{}{}
	}
	return nil
}

func isUnspecifiedAddress(addr string) bool {
	ip := net.ParseIP(addr)
	return ip != nil && ip.IsUnspecified()
}

func (c *SshAegisConfig) printConfig() {
	slog.Info("Using config", "wg_interface", c.WireguardInterface)
	slog.Info("Using config", "sshd_config", c.SshdConfigFile)
	slog.Info("Using config", "ssh_service_name", c.SshServiceName)
	slog.Info("Using config", "status", "up", "addresses", c.ListenAddressesUp)
	slog.Info("Using config", "status", "down", "addresses", c.ListenAddressesDown)
	if len(c.ListenAddressesUnknown) > 0 {
		slog.Info("Using config", "status", "unknown", "addresses", c.ListenAddressesUnknown)
	}
}

func getDefault() SshAegisConfig {
	return SshAegisConfig{
		ListenAddressesDown: []string{"0.0.0.0"},
		SshdConfigFile:      configDefaultSshdConfigFile,
		WireguardInterface:  configDefaultWireguardInterface,
		SshServiceName:      configDefaultSshServiceName,
		MetricsFile:         configDefaultMetricsFile,
	}
}

func readConfig(file string) (*SshAegisConfig, error) {
	conf := getDefault()

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	// reject unknown fields, a typo in a key would otherwise silently fall back to the default value
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&conf); err != nil {
		return nil, fmt.Errorf("could not parse config %q: %w", file, err)
	}
	if decoder.More() {
		return nil, fmt.Errorf("could not parse config %q: unexpected data after JSON object", file)
	}

	return &conf, nil
}
