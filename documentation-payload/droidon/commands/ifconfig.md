+++
title = "ifconfig"
chapter = false
weight = 105
hidden = false
+++

## Summary
List the device's IP addresses.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
This command has no arguments.


## Usage

```
ifconfig
```

## MITRE ATT&CK Mapping

- T1016

## Detailed Summary

Enumerates `net.Interfaces()` in pure Go - it does not shell out to `/system/bin/ifconfig`, which does
not exist on Android 9+. IPv4 and IPv6 are interleaved and sorted as strings.
