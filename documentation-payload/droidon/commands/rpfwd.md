+++
title = "rpfwd"
chapter = false
weight = 114
hidden = false
+++

## Summary
Reverse port forward: the device listens, Mythic dials the destination.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### action

- Description: `start` or `stop`
- Required Value: True
- Default Value: start

#### port

- Description: port the agent listens on, on the device
- Required Value: True
- Default Value: 7000

#### remote_ip

- Description: what Mythic dials for each connection (resolved from the Mythic server)
- Required Value: True
- Default Value: 127.0.0.1

#### remote_port

- Description: port Mythic dials on `remote_ip`
- Required Value: True
- Default Value: 7000



## Usage

```
rpfwd   (action: start, port: 7007, remote_ip: 172.20.0.1, remote_port: 9005)
rpfwd   (action: stop, port: 7007)
```

## MITRE ATT&CK Mapping

- T1090

## Detailed Summary

Data path: `device network -> agent listener -> C2 -> Mythic dials remote_ip:remote_port`. Useful when
something on the device (or on its network) needs to reach a service that only you can reach.

- `remote_ip` is resolved **from the Mythic server**, so `127.0.0.1` means the Mythic container itself.
  To reach your workstation, use the docker gateway (e.g. `172.20.0.1`).
- Each connection becomes its own channel id, and every hop costs one C2 poll, so a request/response
  round trip is at least one `callback_interval`. Lower the interval while using it.
- The agent only needs `port`; `remote_ip`/`remote_port` stay on the Mythic side (visible in Mythic's
  proxies view, and in `callbackport` if you look at the database).
- Ports below 1024 need root. `stop` closes the listener and every live connection for that port.
