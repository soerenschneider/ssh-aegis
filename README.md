# ssh-aegis

[![Go Report Card](https://goreportcard.com/badge/github.com/soerenschneider/ssh-aegis)](https://goreportcard.com/report/github.com/soerenschneider/ssh-aegis)
![test-workflow](https://github.com/soerenschneider/ssh-aegis/actions/workflows/test.yaml/badge.svg)
![release-workflow](https://github.com/soerenschneider/ssh-aegis/actions/workflows/release-container.yaml/badge.svg)
![golangci-lint-workflow](https://github.com/soerenschneider/ssh-aegis/actions/workflows/golangci-lint.yaml/badge.svg)

🚀 **ssh-aegis** is a lightweight, zero-dependency tool that dynamically adjusts your SSH listening address based on the status of your wireguard VPN connection. It helps **reduce SSH attack surface** by ensuring that SSH is only exposed publicly when absolutely necessary.

## ✨ Features
- **Automatic SSH Binding:**
  - If VPN is **UP**, SSH listens only on a predefined internal VPN IP.
  - If VPN is **DOWN**, SSH falls back to listening on a **public address**.
- **Zero Dependencies:** Built using only the Go standard library.
- **Configurable via JSON:** Define VPN interface, IPs, .
- **Metrics Support:** Provides real-time status monitoring.

## 🔐 Security Benefits
✅ **Minimizes SSH Exposure** → Attackers cannot reach SSH when VPN is active.  
✅ **Automated Failover** → Ensures access if VPN disconnects.  
✅ **Zero Dependencies** → No external libraries, reducing supply chain risks.

## 🛠️ How It Works
SSH-Aegis continuously monitors the VPN interface:
1. **VPN Active → SSH on Internal IP** 🛡️
   - Reduces exposure to potential SSH 0-days.
   - Only accessible from within the VPN.
2. **VPN Down → SSH on Public IP** ⚠️
   - Ensures remote access remains available.
   - Auto-switches without manual intervention.

## 📦 Installation
Download a binary for your architecture from the [releases](https://github.com/soerenschneider/ssh-aegis/releases).

### Verifying a release
Every release ships `checksum.sha256`, signed keyless with [cosign](https://github.com/sigstore/cosign) by the
release workflow:

```shell
cosign verify-blob checksum.sha256 \
  --bundle checksum.sha256.sigstore.json \
  --certificate-identity "https://github.com/soerenschneider/ssh-aegis/.github/workflows/release-please.yml@refs/heads/main" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
sha256sum -c checksum.sha256 --ignore-missing
```

A [signify](https://man.openbsd.org/signify) signature (`checksum.sha256.sig`) is added to the release afterwards,
once a local rebuild has confirmed the published binaries are byte-identical:

```shell
# signify, if the release has a checksum.sha256.sig
signify -V -p github.pub -m checksum.sha256
```

Release container images are signed the same way and have an SBOM and build provenance attached:

```shell
cosign verify ghcr.io/soerenschneider/ssh-aegis:<version> \
  --certificate-identity "https://github.com/soerenschneider/ssh-aegis/.github/workflows/release-please.yml@refs/heads/main" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
```

The builds are reproducible: checking out the release tag and running `make release` yields the same checksums.

## 📄 Configuration
Create a JSON configuration file (e.g., `config.json`):

```json
{
  "up": ["10.8.0.1"],
  "down": ["0.0.0.0"],
  "sshd_config_file": "/etc/ssh/sshd_config",
  "ssh_service_name": "ssh",
  "metrics_file": "/var/lib/node_exporter/ssh-aegis.prom",
  "wg": "wg0"
}
```

### Parameters:

## 📝 Explanation of Fields

| Key                    | Type       | Description                                                                 | Default                               | Optional |
|------------------------|------------|-----------------------------------------------------------------------------|---------------------------------------|----------|
| **`up`**               | `[]string` | Addresses to set when the VPN is **UP** (e.g., internal VPN IP).            |                                       |          |
| **`down`**             | `[]string` | Addresses to set when the VPN is **DOWN** (e.g., public IP).                | 0.0.0.0                               |          |
| **`unknown`**          | `[]string` | Addresses to set when VPN status is **unknown** (e.g., temporary failover). |                                       |          |
| **`sshd_config_file`** | `string`   | Path to the SSHD configuration file.                                        | /etc/ssh/sshd_config                  |          |
| **`wg`**               | `string`   | Name of the WireGuard interface being monitored.                            | wg0                                   |          |
| **`ssh_service_name`** | `string`   | Name of the SSH service to restart.                                         | sshd                                  |          |
| **`metrics_file`**     | `string`   | Path to a file where SSH-Aegis logs metrics.                                | /var/lib/node_exporter/ssh_aegis.prom |          |

## 🚀 Usage
Run SSH-Aegis as a background service:

```sh
# ssh-aegis --help
Usage of ssh-aegis:
  -config string
        Path of config file (default "/etc/ssh-aegis.json")
  -debug
        Print debug logs
  -version
        Print version and exit


# ssh-aegis -config config.json
```

## 🛡️ Safety Mechanisms
Since a broken sshd config can lock you out of a machine, ssh-aegis is careful when changing it:

- **Strict config parsing:** Unknown keys in the JSON config are rejected, so a typo does not silently fall back to a default.
- **Pre-flight checks:** On startup, ssh-aegis verifies that `wg` and `sshd` are installed, the SSH unit exists and the current sshd config passes `sshd -t`.
- **Validation before writing:** Every new config is written to a temporary file and checked with `sshd -t` before it replaces the live config.
- **Atomic writes:** The config is replaced via rename, so a crash never leaves a partially written file. File mode, ownership and symlinks are preserved.
- **Rollback:** If sshd does not come up after a restart (e.g. because the VPN address is not assigned yet), the previous config is restored and sshd is restarted again. The change is retried on the next check.
- **Continuous reconciliation:** The config is checked every minute, not only on status changes. Failed changes and restarts are retried and manual edits of the `ListenAddress` lines are corrected.
- **Fail-safe status detection:** If `wg` can not be executed or times out, the status is `unknown` rather than `down`, so a broken tool does not expose SSH publicly.

> [!NOTE]
> Only `ListenAddress` directives in the main sshd config file are managed. Directives in files pulled in via `Include` (e.g. `/etc/ssh/sshd_config.d/`) are not touched. If sshd is socket-activated (`ssh.socket`, default on recent Ubuntu releases), listen addresses are controlled by the socket unit instead of `ListenAddress`.

## 📊 Metrics & Monitoring
SSH-Aegis exposes metrics on via Prometheus NodeExporter.


| Metric Name                                          | Type      | Description                                                            |
|------------------------------------------------------|-----------|------------------------------------------------------------------------|
| **`ssh_aegis_timestamp_seconds`**                    | `gauge`   | The timestamp of the last SSH-Aegis invocation.                        |
| **`ssh_aegis_status`**                               | `gauge`   | Represents the current VPN tunnel status (`up`, `down`, or `unknown`). |
| **`ssh_aegis_last_status_change_timestamp_seconds`** | `gauge`   | Timestamp of the last VPN status change.                               |
| **`ssh_aegis_restart_ssh_errors`**                   | `counter` | Number of errors encountered while restarting the SSH service.         |
| **`ssh_aegis_config_read_errors`**                   | `counter` | Number of errors encountered while reading the configuration file.     |
| **`ssh_aegis_config_write_errors`**                  | `counter` | Number of errors encountered while writing to the configuration file.  |
| **`ssh_aegis_config_validation_errors`**             | `counter` | Number of generated sshd configs rejected by `sshd -t`.                |
| **`ssh_aegis_rollbacks`**                            | `counter` | Number of times the config was rolled back after sshd failed to restart. |



### Systemd Service (Linux)
To ensure SSH-Aegis runs on startup, create a systemd service:

```ini
[Unit]
Description=SSH-Aegis - Dynamic SSH Listener
After=network.target

[Service]
ExecStart=/usr/local/bin/ssh-aegis
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

