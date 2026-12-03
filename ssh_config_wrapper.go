package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const sshdValidationTimeout = 15 * time.Second

// ConfigValidator validates a candidate config file before it replaces the live config.
type ConfigValidator func(path string) error

var ErrConfigValidation = errors.New("config validation failed")

type SshConfigWrapper struct {
	sshConfigFile string
	validate      ConfigValidator
}

func (s *SshConfigWrapper) GetConfig() ([]string, error) {
	inputFile, err := os.Open(s.sshConfigFile)
	if err != nil {
		return nil, err
	}
	defer inputFile.Close()

	var lines []string
	scanner := bufio.NewScanner(inputFile)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

// WriteConfig atomically replaces the config file: the data is written to a temporary file in the same
// directory (keeping mode and ownership of the original), validated, synced to disk and then renamed over
// the original. A crash or a failed validation therefore never leaves a partially written or broken config.
func (s *SshConfigWrapper) WriteConfig(data []string) error {
	// do not replace a symlink with a regular file, write to its target instead
	target, err := filepath.EvalSymlinks(s.sshConfigFile)
	if err != nil {
		return err
	}

	info, err := os.Stat(target)
	if err != nil {
		return err
	}

	dir := filepath.Dir(target)
	tmpName, err := writeTempFile(dir, info, data)
	if err != nil {
		return err
	}

	if s.validate != nil {
		if err := s.validate(tmpName); err != nil {
			_ = os.Remove(tmpName)
			return fmt.Errorf("%w: %w", ErrConfigValidation, err)
		}
	}

	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Remove(tmpName)
		return err
	}

	// persist the rename itself; failing to do so is not fatal as the file has already been replaced
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}

	return nil
}

// writeTempFile writes data to a new temporary file in dir with the permissions and ownership described by
// orig and returns its name. The file is synced and closed; on error it is removed.
func writeTempFile(dir string, orig os.FileInfo, data []string) (name string, err error) {
	tmp, err := os.CreateTemp(dir, ".ssh-aegis-*.tmp")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if err = copyPermissions(tmp, orig); err != nil {
		return "", err
	}

	var content strings.Builder
	for _, line := range data {
		content.WriteString(line)
		content.WriteByte('\n')
	}
	if _, err = tmp.WriteString(content.String()); err != nil {
		return "", err
	}
	if err = tmp.Sync(); err != nil {
		return "", err
	}
	if err = tmp.Close(); err != nil {
		return "", err
	}

	return tmp.Name(), nil
}

// copyPermissions applies the mode and, when running as root, the ownership of orig to f.
func copyPermissions(f *os.File, orig os.FileInfo) error {
	if err := f.Chmod(orig.Mode().Perm()); err != nil {
		return err
	}
	if st, ok := orig.Sys().(*syscall.Stat_t); ok && os.Geteuid() == 0 {
		return f.Chown(int(st.Uid), int(st.Gid))
	}
	return nil
}

// NewSshdValidator returns a validator that runs `sshd -t` against a candidate config file.
func NewSshdValidator(sshdBinary string) ConfigValidator {
	return func(path string) error {
		ctx, cancel := context.WithTimeout(context.Background(), sshdValidationTimeout)
		defer cancel()

		//nolint G204
		out, err := exec.CommandContext(ctx, sshdBinary, "-t", "-f", path).CombinedOutput()
		if err != nil {
			return fmt.Errorf("sshd -t: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}

// findSshd locates the sshd binary, which usually lives in an sbin directory that may not be in PATH.
func findSshd() (string, error) {
	if path, err := exec.LookPath("sshd"); err == nil {
		return path, nil
	}

	for _, candidate := range []string{"/usr/sbin/sshd", "/usr/local/sbin/sshd", "/sbin/sshd", "/usr/bin/sshd"} {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}

	return "", errors.New("sshd binary not found")
}
