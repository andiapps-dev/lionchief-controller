# Changelog

All notable changes to this project are documented here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
this project uses [Semantic Versioning](https://semver.org/).

## [1.0.1] - 2026-12-20

### Changed

- Relicensed from AGPL-3.0-or-later to MIT. Version 1.0.0 remains available
  under the AGPL.

## [1.0.0] - 2026-12-20

### Added

- First public release: an HTTP API that runs a sequence of commands on a
  LionChief train (speed, direction, horn, bell, speech, volume, pitch and
  pauses).
- Talks to the train over a kernel Bluetooth socket, with no BlueZ tools, so
  the image is a single static binary. Images for amd64, arm64 and arm/v7.
- One connection per request, reconnecting if it drops; commands that stop
  something are retried harder.
- Every command is checked before anything is sent to the train.
