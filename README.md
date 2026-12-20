# LionChief Controller

A small, self-hosted HTTP API for **Lionel LionChief** trains. Send one
request with a list of steps (drive, horn, bell, speech, pause) and it plays
them on the train over Bluetooth Low Energy. Handy for Home Assistant,
scripts, or anything else that can send a POST.

It is a single static Go binary. It talks to the train through a Linux
Bluetooth socket, so it needs no `gatttool`, BlueZ libraries or D-Bus.

> Not affiliated with, endorsed by, or sponsored by Lionel. "Lionel" and
> "LionChief" are trademarks of their owner, used here only to describe
> compatibility.

> **There is no authentication.** Anyone who can reach the port can drive the
> train. Keep it on a network you trust, or put a proxy with login in front.

## Requirements

- Linux with a Bluetooth LE adapter in range of the train. BLE is weak through
  floors and walls; a USB extension cable to move the adapter helps.
- The adapter **powered on with LE enabled**. A normal `bluetoothd` setup does
  this. Without `bluetoothd`, see [Headless setups](#headless-setups).
- Docker (or Go 1.27+).
- The train's Bluetooth address (`sudo hcitool lescan`; names start `LC`).
- Close the LionChief phone app: the train takes one connection at a time.

It has been tested with one locomotive and a Realtek (TP-Link UB500) adapter,
in a container on a machine without `bluetoothd`. Reports from other trains,
adapters and setups are welcome.

## Quick start

```bash
docker run -d --name lionchief-controller --network host \
  --restart unless-stopped ghcr.io/andiapps-dev/lionchief-controller:latest
```

Host networking is required: Bluetooth sockets exist only in the host's
network namespace. A [docker-compose.yml](docker-compose.yml) is included.

```bash
curl -X POST http://localhost:8080/commands/AA:BB:CC:DD:EE:FF \
  -H 'Content-Type: application/json' \
  -d '{"commands":[{"over_volume":7},{"horn":true},{"sleep":1},{"horn":false},
       {"bell":true},{"speed":12},{"speak":0},{"sleep":10},
       {"bell":false},{"speed":0}]}'
```

## API

### `POST /commands/{mac_address}`

Runs the commands in order and replies `OK` when the last one finishes, so
set the client timeout longer than the total of your pauses. Each entry has
exactly one key. Requests are handled one at a time.

| Command | Value | Effect |
|---|---|---|
| `speed` | 0 to 31 | Throttle; 0 stops |
| `reverse` | true / false | Direction |
| `horn` | true / false | Horn on or off |
| `bell` | true / false | Bell on or off |
| `speak` | 0 to 255 | Speech phrase; 0 picks one at random |
| `over_volume` | 0 to 7 | Master volume; send it first if the train is quiet |
| `horn_volume`, `bell_volume`, `speech_volume`, `engine_volume` | 0 to 15 | Volume of one sound |
| `horn_pitch`, `bell_pitch` | 0 to 4 | Pitch; 2 is normal |
| `sleep` | seconds, up to 300 | Pause |

- `400`: a bad address or command. Everything is checked first, so **nothing
  is sent to the train**.
- `500`: the train could not be reached, or a command failed partway. The
  train keeps doing whatever it was last told, so it may still be moving.

### `GET /health`, `GET /version`

`/health` says the server is up; it does not check the train.

## Configuration

| Variable | Default | |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `LIONCHIEF_ADDR_TYPE` | `public` | `random` if your train uses a random LE address |
| `TZ` | UTC | Time zone for log timestamps |

## Headless setups

Without `bluetoothd`, an adapter comes up with LE off, and connects are
refused or time out. [contrib/systemd](contrib/systemd) has a script and timer
that fix this:

```bash
sudo install -m755 contrib/systemd/lionchief-hci-init /usr/local/sbin/
sudo cp contrib/systemd/lionchief-hci.{service,timer} /etc/systemd/system/
sudo systemctl daemon-reload && sudo systemctl enable --now lionchief-hci.timer
```

## Troubleshooting

- **Connection timed out or refused, train is on:** check range, close the
  phone app, and power-cycle the train.
- **Still failing although the adapter looks fine:** an adapter can get stuck.
  `sudo hciconfig hci0 down && sudo hciconfig hci0 up` (or re-run the init
  script) has cleared it.
- **Moves but silent:** send `{"over_volume":7}`. The speaker is in the tender
  on some locomotives, so check it is connected.

## Kubernetes

[examples/kubernetes.yaml](examples/kubernetes.yaml) is an untested starting
point. It needs `hostNetwork`, a node with an adapter, and a kernel with
Bluetooth support.

## Development

```bash
./test.sh        # vet, build, tests and the 95% coverage gate
./build.sh       # Docker image; ./build.sh local for a binary
./run.sh         # run the local image
```

`att.go` is the few parts of the BLE attribute protocol needed to write one
characteristic (handle `0x25`); `dial.go`, the only file that needs real
hardware, is left out of the coverage figure. Each command on the wire is
`00`, the command bytes, then a checksum that makes the bytes sum to 0.

## Releasing

Move the `[Unreleased]` notes in [CHANGELOG.md](CHANGELOG.md) under a version
heading and push a `vX.Y.Z` tag. CI re-runs the tests, publishes
`ghcr.io/andiapps-dev/lionchief-controller` for amd64, arm64 and arm/v7, and
creates a GitHub Release.

## Credits

- **[Property404/lionchief-controller](https://github.com/Property404/lionchief-controller)**
  (MIT) worked out the protocol by capturing the LionChief app's traffic. This
  project started as a Python port and was later rewritten in Go. Its MIT
  notice is in [NOTICE](NOTICE).

## License

GNU Affero General Public License v3.0 or later: see [LICENSE](LICENSE). If
you run a modified version as a network service, you must offer its source to
the people using it.
