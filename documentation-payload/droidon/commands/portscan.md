+++
title = "portscan"
chapter = false
weight = 109
hidden = false
+++

## Summary
Scan hosts for open TCP ports, from the device's point of view.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### hosts

- Description: IPs, hostnames, or CIDR ranges
- Required Value: True
- Default Value: None

#### ports

- Description: single ports, ranges like `8000-8100`, or `-` for 1-65535
- Required Value: True
- Default Value: None



## Usage

```
portscan   (hosts: 10.0.0.0/24, ports: 22,80,443,8000-8100)
portscan   (hosts: 127.0.0.1, ports: -)
```

## MITRE ATT&CK Mapping

- T1046

## Detailed Summary

A port is `open` only if a full TCP handshake completes within 500ms, so filtered ports and slow hosts
show up as closed. Up to 100 sockets are in flight per host. Every loop checks the job stop flag, so
`jobkill` works mid-scan. Hostnames are resolved with Go's own resolver, which on Android only reads
`/system/etc/resolv.conf` - prefer IPs and CIDRs.

The result is one JSON document per task:

```json
[{"range": "127.0.0.1", "hosts": [{"ip": "127.0.0.1", "open_ports": [8899]}]}]
```
