+++
title = "print_c2"
chapter = false
weight = 110
hidden = false
+++

## Summary
Dump the C2 profiles compiled into this agent and their configuration.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
This command has no arguments.


## Usage

```
print_c2
```

## MITRE ATT&CK Mapping

- None

## Detailed Summary

Useful after `update_c2`-style tuning, and for confirming what a payload was actually built with.
**OPSEC:** the dump includes the current AES key, so treat the output as a secret.
