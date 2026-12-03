package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const (
	defaultConfigFile = "/etc/ssh-aegis.json"
	checkInterval     = 1 * time.Minute
)

var (
	flagConfigFile   string
	flagDebug        bool
	flagPrintVersion bool

	// set via ldflags
	BuildVersion string
	CommitHash   string

	GoVersion = strings.TrimPrefix(runtime.Version(), "go")
)

func parseFlags() {
	flag.StringVar(&flagConfigFile, "config", defaultConfigFile, "Path of config file")
	flag.BoolVar(&flagDebug, "debug", false, "Print debug logs")
	flag.BoolVar(&flagPrintVersion, "version", false, "Print version and exit")
	flag.Parse()
}

func main() {
	parseFlags()

	if flagPrintVersion {
		//nolint forbidigo
		fmt.Println(fmt.Sprintf("%s %s go%s", BuildVersion, CommitHash, GoVersion))
		os.Exit(0)
	}

	setupLogging()
	slog.Info("Starting ssh-aegis", "version", BuildVersion, "go", GoVersion)
	slog.Info("Reading config", "file", flagConfigFile)
	config, err := readConfig(flagConfigFile)
	if err != nil {
		log.Fatal("could not read config: ", err)
	}

	slog.Info("Validating config")
	if err := config.Validate(); err != nil {
		log.Fatal("config is invalid: ", err)
	}
	config.printConfig()

	if _, err := exec.LookPath("wg"); err != nil {
		log.Fatal("could not find 'wg' binary, is wireguard-tools installed? ", err)
	}

	sshdBinary, err := findSshd()
	if err != nil {
		log.Fatal("could not find sshd binary, needed to validate config changes: ", err)
	}

	var statusSource TunnelStatusSource = &WgStatus{interfaceName: config.WireguardInterface}
	var serviceProvider ServiceReloader = &Systemd{unitName: config.SshServiceName}

	slog.Info("Checking if ssh service unit exists", "name", config.SshServiceName)
	if err := serviceProvider.UnitExists(); err != nil {
		log.Fatal("unit for ssh does not exist: ", err)
	}

	validator := NewSshdValidator(sshdBinary)
	slog.Info("Validating current sshd config", "sshd", sshdBinary, "file", config.SshdConfigFile)
	if err := validator(config.SshdConfigFile); err != nil {
		log.Fatal("current sshd config is invalid, refusing to manage it: ", err)
	}

	sshConfigWrapper := &SshConfigWrapper{sshConfigFile: config.SshdConfigFile, validate: validator}
	ssh, err := NewSshAegis(sshConfigWrapper, statusSource, serviceProvider, config)
	if err != nil {
		log.Fatal("could not build app: ", err)
	}

	metricsWriter, err := buildMetricsWriter(config)
	if err != nil {
		log.Fatal("could not build metrics writer: ", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	run(ctx, ssh, metricsWriter)
}

func run(ctx context.Context, ssh *SshAegis, metricsWriter *MetricsWriter) {
	t := time.NewTicker(checkInterval)
	defer t.Stop()

	metricsErrorLogged := false
	tick := func() {
		ssh.Check()
		if metricsWriter == nil {
			return
		}
		if err := metricsWriter.Dump(); err != nil {
			// only log the first of consecutive errors to not spam the logs
			if !metricsErrorLogged {
				slog.Warn("can not write metrics data", "err", err)
				metricsErrorLogged = true
			}
		} else {
			metricsErrorLogged = false
		}
	}

	tick()
	for {
		select {
		case <-t.C:
			tick()
		case <-ctx.Done():
			slog.Info("Received signal, bye")
			return
		}
	}
}

func buildMetricsWriter(config *SshAegisConfig) (*MetricsWriter, error) {
	if config.MetricsFile == "" {
		return nil, nil
	}

	basePath := filepath.Dir(config.MetricsFile)
	_, err := os.Stat(basePath)

	if err != nil && os.IsNotExist(err) {
		isUsingDefaultValue := config.MetricsFile == configDefaultMetricsFile
		if isUsingDefaultValue {
			slog.Warn("Disabling metrics writer, path does not exist", "path", basePath)
		} else {
			return nil, fmt.Errorf("base path for writing metrics does not exist: %w", err)
		}
	}

	return NewMetricsWriter(config.MetricsFile)
}

func setupLogging() {
	var level slog.Leveler = slog.LevelInfo
	if flagDebug {
		level = slog.LevelDebug
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})

	logger := slog.New(handler)
	slog.SetDefault(logger)
}
