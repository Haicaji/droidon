+++
title = "socks"
chapter = false
weight = 117
hidden = false
+++

## Summary
Start or stop a SOCKS5 proxy that exits through the device.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### action

- Description: `start`, `stop`, or `flush` to drop every open connection
- Required Value: True
- Default Value: start

#### port

- Description: port Mythic listens on for SOCKS5
- Required Value: True
- Default Value: 7005

#### username

- Description: optional SOCKS5 username
- Required Value: False
- Default Value: None

#### password

- Description: optional SOCKS5 password
- Required Value: False
- Default Value: None



## Usage

```
socks   (action: start, port: 7005)
socks   (action: stop, port: 7005)
```

## MITRE ATT&CK Mapping

- T1572

## Detailed Summary

This is the opposite direction from `rpfwd`: Mythic opens the SOCKS5 listener and the device dials the
destinations, so `127.0.0.1` inside the proxy means *the device*, not your machine.

```
curl --socks5-hostname 127.0.0.1:7005 http://127.0.0.1:8899/
```

- The port is bound on the Mythic **server**. Only `MYTHIC_SERVER_DYNAMIC_PORTS` (7000-7010 by
  default) are published, so pick a port in that range if you want to reach it from outside Docker.
- Set `username`/`password` if the port is reachable by anyone but you.
- Throughput is roughly one chunk per sleep interval, so lower the interval while pivoting.
- After `stop`, Docker may keep the host-side socket bound until `mythic_server` is restarted; the
  listener inside Mythic is already gone (`docker exec mythic_server ss -ltn` to confirm).
