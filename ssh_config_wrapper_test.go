package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSshConfigWrapper_GetConfig(t *testing.T) {
	type fields struct {
		sshConfigFile string
	}
	tests := []struct {
		name    string
		fields  fields
		want    []string
		wantErr bool
	}{
		{
			name: "happy case",
			fields: fields{
				sshConfigFile: "contrib/configs/sshd_config1.txt",
			},
			want: []string{
				"Some option",
				"ListenAddress 1.2.3.4",
				"Some other option",
			},
			wantErr: false,
		},
		{
			name: "non existent config",
			fields: fields{
				sshConfigFile: "contrib/configs/non-existent",
			},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &SshConfigWrapper{
				sshConfigFile: tt.fields.sshConfigFile,
			}
			got, err := s.GetConfig()
			if (err != nil) != tt.wantErr {
				t.Errorf("GetConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetConfig() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSshConfigWrapper_WriteConfig(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "sample")
	if err != nil {
		t.Errorf("could not create tmp file: %v", err)
	}

	defer os.Remove(tmpFile.Name())

	s := &SshConfigWrapper{
		sshConfigFile: tmpFile.Name(),
	}

	data := []string{
		"Line 1",
		"Line 2",
		"Line 3",
	}

	if err := s.WriteConfig(data); err != nil {
		t.Errorf("WriteConfig() error = %v", err)
	}

	read, err := s.GetConfig()
	if err != nil {
		t.Errorf("reading config back from GetConfig() error = %v", err)
	}

	if !reflect.DeepEqual(read, data) {
		t.Errorf("written data does not match expected data: written=%v, read=%v", data, read)
	}
}

func TestSshConfigWrapper_WriteConfig_preservesModeAndFollowsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sshd_config")
	if err := os.WriteFile(target, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	s := &SshConfigWrapper{sshConfigFile: link}
	if err := s.WriteConfig([]string{"new"}); err != nil {
		t.Fatalf("WriteConfig() error = %v", err)
	}

	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink was replaced: %v", err)
	}
	fi, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode not preserved, got %v", fi.Mode().Perm())
	}
	if data, _ := os.ReadFile(target); string(data) != "new\n" {
		t.Errorf("unexpected content %q", data)
	}
	assertNoTempFiles(t, dir)
}

func TestSshConfigWrapper_WriteConfig_validationFailureKeepsOriginal(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "sshd_config")
	if err := os.WriteFile(target, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var validated string
	s := &SshConfigWrapper{sshConfigFile: target, validate: func(path string) error {
		data, _ := os.ReadFile(path)
		validated = string(data)
		return errors.New("bad config")
	}}

	err := s.WriteConfig([]string{"new"})
	if !errors.Is(err, ErrConfigValidation) {
		t.Fatalf("expected ErrConfigValidation, got %v", err)
	}
	if validated != "new\n" {
		t.Errorf("validator did not see candidate config, got %q", validated)
	}
	if data, _ := os.ReadFile(target); string(data) != "old\n" {
		t.Errorf("original config was modified: %q", data)
	}
	assertNoTempFiles(t, dir)
}

func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()
	matches, _ := filepath.Glob(filepath.Join(dir, ".ssh-aegis-*"))
	if len(matches) > 0 {
		t.Errorf("temp files left behind: %v", matches)
	}
}
