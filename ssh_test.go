package main

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func Test_getListenAddressIndices(t *testing.T) {
	type args struct {
		lines []string
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{
			name: "happy case",
			args: args{
				lines: []string{
					"Some value",
					"ListenAddress 1.2.3.4",
					"Some value",
					"Some value",
					"ListenAddress 4.3.2.1",
					"Some value",
					"Some value",
					"Some value",
					"ListenAddress ::",
				},
			},
			want: []int{1, 4, 8},
		},
		{
			name: "no listen address",
			args: args{
				lines: []string{
					"Some value",
					"Some value",
					"Some value",
					"Some value",
					"Some value",
					"Some value",
				},
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getListenAddressIndices(tt.args.lines); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getListenAddressIndices() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_getConfiguredListenAddresses(t *testing.T) {
	type args struct {
		data []string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			name: "happy case",
			args: args{
				data: []string{
					"Some value",
					"ListenAddress 1.2.3.4",
					"Some value",
					"Some value",
					"ListenAddress 4.3.2.1",
					"Some value",
					"Some value",
					"Some value",
					"ListenAddress ::",
				},
			},
			want: []string{
				"1.2.3.4",
				"4.3.2.1",
				"::",
			},
		},
		{
			name: "no listen addresses",
			args: args{
				data: []string{
					"Some value",
					"Some value",
					"Some value",
					"Some value",
					"Some value",
					"Some value",
				},
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getConfiguredListenAddresses(tt.args.data); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getConfiguredListenAddresses() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_parseListenAddress(t *testing.T) {
	tests := []struct {
		line     string
		wantAddr string
		wantOk   bool
	}{
		{line: "ListenAddress 1.2.3.4", wantAddr: "1.2.3.4", wantOk: true},
		{line: "listenaddress 1.2.3.4", wantAddr: "1.2.3.4", wantOk: true},
		{line: "  ListenAddress\t1.2.3.4  ", wantAddr: "1.2.3.4", wantOk: true},
		{line: "ListenAddress=1.2.3.4", wantAddr: "1.2.3.4", wantOk: true},
		{line: "ListenAddress = ::", wantAddr: "::", wantOk: true},
		{line: "ListenAddress 1.2.3.4 rdomain foo", wantAddr: "1.2.3.4", wantOk: true},
		{line: "ListenAddress ", wantAddr: "", wantOk: false},
		{line: "#ListenAddress 1.2.3.4", wantOk: false},
		{line: "# ListenAddress 1.2.3.4", wantOk: false},
		{line: "ListenAddressFoo 1.2.3.4", wantOk: false},
		{line: "Port 22", wantOk: false},
		{line: "", wantOk: false},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			addr, ok := parseListenAddress(tt.line)
			if ok != tt.wantOk || addr != tt.wantAddr {
				t.Errorf("parseListenAddress(%q) = (%q, %v), want (%q, %v)", tt.line, addr, ok, tt.wantAddr, tt.wantOk)
			}
		})
	}
}

func Test_replaceListenAddresses(t *testing.T) {
	tests := []struct {
		name       string
		config     []string
		wanted     []string
		wantConfig []string
	}{
		{
			name: "replace listen addresses, append at beginning",
			config: []string{
				"ListenAddress 1.2.3.4",
				"Unrelated",
				"ListenAddress 4.3.2.1",
				"Other option",
			},
			wanted: []string{"9.9.9.9", "1.2.3.4"},
			wantConfig: []string{
				"ListenAddress 9.9.9.9",
				"ListenAddress 1.2.3.4",
				"Unrelated",
				"Other option",
			},
		},
		{
			name: "replace listen addresses, append at end",
			config: []string{
				"Unrelated",
				"Other option",
				"ListenAddress 1.2.3.4",
				"ListenAddress 4.3.2.1",
			},
			wanted: []string{"9.9.9.9", "1.2.3.4"},
			wantConfig: []string{
				"Unrelated",
				"Other option",
				"ListenAddress 9.9.9.9",
				"ListenAddress 1.2.3.4",
			},
		},
		{
			name:   "add listen addresses",
			config: []string{"Unrelated", "Other option"},
			wanted: []string{"1.2.3.4"},
			wantConfig: []string{
				"ListenAddress 1.2.3.4",
				"Unrelated",
				"Other option",
			},
		},
		{
			name: "replace indented and lower case directives, keep comments",
			config: []string{
				"# ListenAddress 0.0.0.0",
				"Unrelated",
				"  listenaddress 4.3.2.1",
				"ListenAddress=5.5.5.5",
			},
			wanted: []string{"1.2.3.4"},
			wantConfig: []string{
				"# ListenAddress 0.0.0.0",
				"Unrelated",
				"ListenAddress 1.2.3.4",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := slices.Clone(tt.config)
			got := replaceListenAddresses(tt.config, tt.wanted)
			if !reflect.DeepEqual(got, tt.wantConfig) {
				t.Errorf("replaceListenAddresses() = %v, want %v", got, tt.wantConfig)
			}
			if !reflect.DeepEqual(orig, tt.config) {
				t.Errorf("replaceListenAddresses() modified its input: %v", tt.config)
			}
		})
	}
}

func Test_listenAddressesMatch(t *testing.T) {
	tests := []struct {
		name   string
		config []string
		wanted []string
		want   bool
	}{
		{name: "nothing to do, no wanted addresses", config: []string{""}, wanted: nil, want: true},
		{name: "needs adding, no listenaddress configured", config: []string{"Some option", "Other option"}, wanted: []string{"1.2.3.4"}, want: false},
		{name: "needs adding, 1 different listenaddress configured", config: []string{"Some option", "ListenAddress 4.3.2.1"}, wanted: []string{"1.2.3.4"}, want: false},
		{name: "no adding needed, listenaddress already configured", config: []string{"Some option", "ListenAddress 1.2.3.4"}, wanted: []string{"1.2.3.4"}, want: true},
		{name: "order does not matter", config: []string{"ListenAddress ::", "ListenAddress 1.2.3.4"}, wanted: []string{"1.2.3.4", "::"}, want: true},
		{name: "duplicate configured address is a mismatch", config: []string{"ListenAddress 1.2.3.4", "ListenAddress 1.2.3.4"}, wanted: []string{"1.2.3.4"}, want: false},
		{name: "extra configured address is a mismatch", config: []string{"ListenAddress 1.2.3.4", "ListenAddress 0.0.0.0"}, wanted: []string{"1.2.3.4"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := listenAddressesMatch(tt.config, tt.wanted); got != tt.want {
				t.Errorf("listenAddressesMatch() = %v, want %v", got, tt.want)
			}
		})
	}
}

type dummyConfigWrapper struct {
	config    []string
	writes    int
	failWrite error
}

func (d *dummyConfigWrapper) GetConfig() ([]string, error) {
	return slices.Clone(d.config), nil
}

func (d *dummyConfigWrapper) WriteConfig(data []string) error {
	if d.failWrite != nil {
		return d.failWrite
	}
	d.writes++
	d.config = slices.Clone(data)
	return nil
}

type dummyStatus struct {
	status TunnelStatus
}

func (d *dummyStatus) GetStatus() TunnelStatus {
	return d.status
}

type dummyService struct {
	// results are consumed in order, nil once exhausted
	results  []error
	restarts int
}

func (d *dummyService) RestartSsh() error {
	d.restarts++
	if len(d.results) == 0 {
		return nil
	}
	err := d.results[0]
	d.results = d.results[1:]
	return err
}

func (d *dummyService) UnitExists() error {
	return nil
}

func newTestAegis(t *testing.T, cfg *dummyConfigWrapper, status *dummyStatus, svc *dummyService) *SshAegis {
	t.Helper()
	metrics = Metrics{}
	s, err := NewSshAegis(cfg, status, svc, &SshAegisConfig{
		ListenAddressesUp:   []string{"10.0.0.1"},
		ListenAddressesDown: []string{"0.0.0.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSshAegis_Check_switchesAndIsIdempotent(t *testing.T) {
	cfg := &dummyConfigWrapper{config: []string{"Port 22", "ListenAddress 0.0.0.0"}}
	status := &dummyStatus{status: Up}
	svc := &dummyService{}
	s := newTestAegis(t, cfg, status, svc)

	s.Check()
	if !reflect.DeepEqual(cfg.config, []string{"Port 22", "ListenAddress 10.0.0.1"}) {
		t.Fatalf("unexpected config: %v", cfg.config)
	}
	if svc.restarts != 1 {
		t.Fatalf("expected 1 restart, got %d", svc.restarts)
	}

	s.Check()
	if cfg.writes != 1 || svc.restarts != 1 {
		t.Fatalf("expected no further changes, got writes=%d restarts=%d", cfg.writes, svc.restarts)
	}

	status.status = Down
	s.Check()
	if !reflect.DeepEqual(cfg.config, []string{"Port 22", "ListenAddress 0.0.0.0"}) {
		t.Fatalf("unexpected config: %v", cfg.config)
	}
}

func TestSshAegis_Check_unknownIsIgnored(t *testing.T) {
	cfg := &dummyConfigWrapper{config: []string{"ListenAddress 1.1.1.1"}}
	svc := &dummyService{}
	s := newTestAegis(t, cfg, &dummyStatus{status: Unknown}, svc)

	s.Check()
	if cfg.writes != 0 || svc.restarts != 0 {
		t.Fatalf("expected no changes for unknown status, got writes=%d restarts=%d", cfg.writes, svc.restarts)
	}
}

func TestSshAegis_Check_correctsDrift(t *testing.T) {
	cfg := &dummyConfigWrapper{config: []string{"ListenAddress 10.0.0.1"}}
	svc := &dummyService{}
	s := newTestAegis(t, cfg, &dummyStatus{status: Up}, svc)

	s.Check()
	if cfg.writes != 0 {
		t.Fatalf("expected no write, got %d", cfg.writes)
	}

	cfg.config = []string{"ListenAddress 0.0.0.0"}
	s.Check()
	if !reflect.DeepEqual(cfg.config, []string{"ListenAddress 10.0.0.1"}) || svc.restarts != 1 {
		t.Fatalf("drift not corrected: config=%v restarts=%d", cfg.config, svc.restarts)
	}
}

func TestSshAegis_Check_rollsBackOnFailedRestartAndRetries(t *testing.T) {
	original := []string{"ListenAddress 0.0.0.0"}
	cfg := &dummyConfigWrapper{config: slices.Clone(original)}
	svc := &dummyService{results: []error{errors.New("bind failed"), nil}}
	s := newTestAegis(t, cfg, &dummyStatus{status: Up}, svc)

	s.Check()
	if !reflect.DeepEqual(cfg.config, original) {
		t.Fatalf("expected rollback to %v, got %v", original, cfg.config)
	}
	if svc.restarts != 2 || metrics.Rollbacks != 1 || metrics.RestartSshErrors != 1 {
		t.Fatalf("unexpected counters: restarts=%d rollbacks=%d restartErrors=%d", svc.restarts, metrics.Rollbacks, metrics.RestartSshErrors)
	}
	if s.restartPending {
		t.Fatal("restart should not be pending after successful rollback restart")
	}

	// next check retries the change, this time successfully
	s.Check()
	if !reflect.DeepEqual(cfg.config, []string{"ListenAddress 10.0.0.1"}) {
		t.Fatalf("expected retry to apply config, got %v", cfg.config)
	}
}

func TestSshAegis_Check_retriesPendingRestart(t *testing.T) {
	cfg := &dummyConfigWrapper{config: []string{"ListenAddress 0.0.0.0"}}
	// restart with new config fails, rollback restart fails as well
	svc := &dummyService{results: []error{errors.New("fail"), errors.New("fail")}}
	s := newTestAegis(t, cfg, &dummyStatus{status: Unknown}, svc)
	s.addressConfiguration[Unknown] = []string{"10.0.0.1"}

	s.Check()
	if !s.restartPending {
		t.Fatal("expected restart to be pending")
	}

	// status is now ignored, but the pending restart must still be retried
	s.addressConfiguration[Unknown] = nil
	s.Check()
	if s.restartPending || svc.restarts != 3 {
		t.Fatalf("expected pending restart to be retried, pending=%v restarts=%d", s.restartPending, svc.restarts)
	}
}

func TestSshAegis_Check_validationErrorDoesNotRestart(t *testing.T) {
	cfg := &dummyConfigWrapper{config: []string{"ListenAddress 0.0.0.0"}, failWrite: ErrConfigValidation}
	svc := &dummyService{}
	s := newTestAegis(t, cfg, &dummyStatus{status: Up}, svc)

	s.Check()
	if svc.restarts != 0 || metrics.ConfigValidationErrors != 1 {
		t.Fatalf("unexpected: restarts=%d validationErrors=%d", svc.restarts, metrics.ConfigValidationErrors)
	}
}
