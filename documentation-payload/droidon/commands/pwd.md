+++
title = "pwd"
chapter = false
weight = 113
hidden = false
+++

## Summary
Print the agent's current working directory.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
This command has no arguments.


## Usage

```
pwd
```

## MITRE ATT&CK Mapping

- T1083

## Detailed Summary

Returns the same value the callback's `cwd` field should contain. Mostly useful to confirm that `cd`
worked, since the working directory is per-process and every task runs in its own goroutine.
