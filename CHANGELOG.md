# Changelog

What changed in each version of CPUeater, newest first.

## 0.1.2 - 2026-12-22

### Added

- **Alerts.** `CPUeater watch` keeps watching, and tells you when an app starts being throttled and when it is fixed. It waits for two bad scans in a row, so short peaks stay quiet.
- **Slack, Microsoft Teams, Discord, Mattermost** and other tools that accept webhooks. Set `CPUEATER_WEBHOOK` to the address you get from them.
- **Runs in the background.** `CPUeater start` runs it as a systemd service that comes back after a crash or a reboot. `CPUeater stop` ends it.
- **`run.sh`** runs CPUeater without installing anything.
- `CPUeater help` lists all commands.
- A banner in the README.

### Changed

- The download is now about 7 MB, up from 2.5 MB. Sending alerts needs more of the Go library.

### Security

- The webhook address is saved in a file that only its owner can read, and never appears in a log or an error message.

## 0.1.1 - 2026-12-22

### Changed

- The project moved to `github.com/jouhariya/CPUeater`. Use this address with `go install`.

## 0.1.0 - 2026-12-22

First release.

- Scan every service, container and desktop app on a Linux machine with cgroup v2.
- Explain why an app is throttled: limit too low, short bursts or too many threads.
- Suggest a fix for each cause.
- `eat` creates throttling on purpose, and `bench` measures p50 and p99.
- Downloads for Intel/AMD and ARM.
