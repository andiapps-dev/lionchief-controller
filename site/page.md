---
slug: lionchief-controller
order: 50
name: "LionChief Controller"
title: "Control Lionel LionChief trains from Home Assistant | andiApps"
description: "A self-hosted HTTP API for Lionel LionChief trains over Bluetooth LE: speed, horn, bell, speech and volume, from Home Assistant, scripts or curl."
heading: "Control a Lionel LionChief train over HTTP"
lead: "Send one request with a list of steps and it plays them on the train over Bluetooth Low Energy. Works with Home Assistant, scripts or anything that can send a POST."
card: "A self-hosted HTTP API for Lionel LionChief trains over Bluetooth LE: speed, horn, bell, speech and volume. A single Go binary with no BlueZ tools."
kind: "Hardware · Home Assistant"
color: orange
tags: ["Lionel LionChief", "Bluetooth LE", "Go", "Docker", "Home Assistant"]
command: "docker pull ghcr.io/andiapps-dev/lionchief-controller"
os: "Linux"
category: UtilitiesApplication
docker: true
---
## What you need

- Linux with a Bluetooth LE adapter in range of the train.
- Docker, or Go 1.27+ to build it.
- The train's Bluetooth address (`sudo hcitool lescan`; names start with `LC`).
- The LionChief phone app closed, because the train takes one connection at a time.

## Install

```
docker run -d --name lionchief-controller --network host \
  --restart unless-stopped ghcr.io/andiapps-dev/lionchief-controller:latest
```

Host networking is required for Bluetooth.

## Drive the train

```
curl -X POST http://localhost:8080/commands/AA:BB:CC:DD:EE:FF \
  -H 'Content-Type: application/json' \
  -d '{"commands":[{"over_volume":7},{"horn":true},{"sleep":1},{"horn":false},
       {"bell":true},{"speed":12},{"speak":0},{"sleep":10},
       {"bell":false},{"speed":0}]}'
```

Commands cover speed, direction, horn, bell, speech, pitch and volume. The [full list is in the README](https://github.com/andiapps-dev/lionchief-controller#api).

## Good to know

There is no authentication: anyone who can reach the port can drive the train. It has been tested with one locomotive and one adapter, so reports from other setups are welcome.

Not affiliated with, endorsed by or sponsored by Lionel. The names are used only to describe compatibility. The protocol was worked out by [Property404/lionchief-controller](https://github.com/Property404/lionchief-controller).

Free and open source under the MIT license.
