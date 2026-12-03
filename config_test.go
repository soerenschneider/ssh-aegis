package main

import (
	"os"
	"path/filepath"
	"testing"
)

var (
	testValidAddressesMixed []string = []string{"0.0.0.0", "::"}
	testValidAddressIpv4    []string = []string{"0.0.0.0"}
	testValidAddressIpv6    []string = []string{"::"}
	testInvalidAddressIpv4  []string = []string{"127.0.0.0.1"}
)

const validSshConfigFile = "contrib/configs/sshd_config1.txt"

func TestSshAegisConfig_Validate(t *testing.T) {
	type fields struct {
		ListenAddressesUp      []string
		ListenAddressesDown    []string
		ListenAddressesUnknown []string
		SshdConfigFile         string
		WireguardInterface     string
		SshServiceName         string
		MetricsFile            string
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "happy case, no unknown address",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv4,
				ListenAddressesDown:    testValidAddressIpv6,
				ListenAddressesUnknown: nil,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "wg0",
				SshServiceName:         "ssh",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: false,
		},
		{
			name: "happy case, unknown address",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv4,
				ListenAddressesDown:    testValidAddressIpv6,
				ListenAddressesUnknown: testValidAddressesMixed,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "wg0",
				SshServiceName:         "ssh",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: false,
		},
		{
			name: "empty down address",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv4,
				ListenAddressesDown:    nil,
				ListenAddressesUnknown: nil,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "wg0",
				SshServiceName:         "ssh",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: true,
		},
		{
			name: "empty up address",
			fields: fields{
				ListenAddressesUp:      nil,
				ListenAddressesDown:    testValidAddressIpv4,
				ListenAddressesUnknown: nil,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "wg0",
				SshServiceName:         "ssh",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: true,
		},
		{
			name: "invalid unknown address",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv6,
				ListenAddressesDown:    testValidAddressIpv4,
				ListenAddressesUnknown: testInvalidAddressIpv4,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "wg0",
				SshServiceName:         "ssh",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: true,
		},
		{
			name: "using same addresses for up and down states",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv4,
				ListenAddressesDown:    testValidAddressIpv4,
				ListenAddressesUnknown: nil,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "wg0",
				SshServiceName:         "ssh",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: true,
		},
		{
			name: "non-existing sshd config",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv4,
				ListenAddressesDown:    testValidAddressIpv6,
				ListenAddressesUnknown: nil,
				SshdConfigFile:         "nonexistent",
				WireguardInterface:     "wg0",
				SshServiceName:         "ssh",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: true,
		},
		{
			name: "empty ssh service name",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv4,
				ListenAddressesDown:    testValidAddressIpv6,
				ListenAddressesUnknown: nil,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "wg0",
				SshServiceName:         "",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: true,
		},
		{
			name: "empty wg interface name",
			fields: fields{
				ListenAddressesUp:      testValidAddressIpv4,
				ListenAddressesDown:    testValidAddressIpv6,
				ListenAddressesUnknown: nil,
				SshdConfigFile:         validSshConfigFile,
				WireguardInterface:     "",
				SshServiceName:         "sshd",
				MetricsFile:            "contrib/configs/test.prom",
			},
			wantErr: true,
		},
		{
			name: "up and down equal in different order",
			fields: fields{
				ListenAddressesUp:   []string{"::", "0.0.0.0"},
				ListenAddressesDown: testValidAddressesMixed,
				SshdConfigFile:      validSshConfigFile,
				WireguardInterface:  "wg0",
				SshServiceName:      "ssh",
			},
			wantErr: true,
		},
		{
			name: "duplicate address",
			fields: fields{
				ListenAddressesUp:   []string{"10.0.0.1", "10.0.0.1"},
				ListenAddressesDown: testValidAddressIpv4,
				SshdConfigFile:      validSshConfigFile,
				WireguardInterface:  "wg0",
				SshServiceName:      "ssh",
			},
			wantErr: true,
		},
		{
			name: "ssh service name looks like a flag",
			fields: fields{
				ListenAddressesUp:   testValidAddressIpv6,
				ListenAddressesDown: testValidAddressIpv4,
				SshdConfigFile:      validSshConfigFile,
				WireguardInterface:  "wg0",
				SshServiceName:      "--now",
			},
			wantErr: true,
		},
		{
			name: "ssh service name with template instance",
			fields: fields{
				ListenAddressesUp:   testValidAddressIpv6,
				ListenAddressesDown: testValidAddressIpv4,
				SshdConfigFile:      validSshConfigFile,
				WireguardInterface:  "wg0",
				SshServiceName:      "sshd@main.service",
			},
			wantErr: false,
		},
		{
			name: "invalid wg interface name",
			fields: fields{
				ListenAddressesUp:   testValidAddressIpv6,
				ListenAddressesDown: testValidAddressIpv4,
				SshdConfigFile:      validSshConfigFile,
				WireguardInterface:  "wg0; rm -rf",
				SshServiceName:      "ssh",
			},
			wantErr: true,
		},
		{
			name: "wg interface name too long",
			fields: fields{
				ListenAddressesUp:   testValidAddressIpv6,
				ListenAddressesDown: testValidAddressIpv4,
				SshdConfigFile:      validSshConfigFile,
				WireguardInterface:  "wg0123456789abcdef",
				SshServiceName:      "ssh",
			},
			wantErr: true,
		},
		{
			name: "sshd config is a directory",
			fields: fields{
				ListenAddressesUp:   testValidAddressIpv6,
				ListenAddressesDown: testValidAddressIpv4,
				SshdConfigFile:      "contrib/configs",
				WireguardInterface:  "wg0",
				SshServiceName:      "ssh",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &SshAegisConfig{
				ListenAddressesUp:      tt.fields.ListenAddressesUp,
				ListenAddressesDown:    tt.fields.ListenAddressesDown,
				ListenAddressesUnknown: tt.fields.ListenAddressesUnknown,
				SshdConfigFile:         tt.fields.SshdConfigFile,
				WireguardInterface:     tt.fields.WireguardInterface,
				SshServiceName:         tt.fields.SshServiceName,
				MetricsFile:            tt.fields.MetricsFile,
			}
			if err := c.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_readConfig(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{name: "valid", content: `{"up": ["10.0.0.1"], "wg": "wg1"}`, wantErr: false},
		{name: "unknown field", content: `{"up": ["10.0.0.1"], "wg_interface": "wg1"}`, wantErr: true},
		{name: "trailing data", content: `{"up": ["10.0.0.1"]} {}`, wantErr: true},
		{name: "invalid json", content: `{"up": `, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			conf, err := readConfig(path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("readConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && (conf.WireguardInterface != "wg1" || conf.SshServiceName != configDefaultSshServiceName) {
				t.Errorf("unexpected config: %+v", conf)
			}
		})
	}
}
