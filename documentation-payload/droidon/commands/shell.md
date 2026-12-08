+++
title = "shell"
chapter = false
weight = 115
hidden = false
+++

## Summary
Run a command through the device's shell.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### command

- Description: the command line to execute
- Required Value: True
- Default Value: None



## Usage

```
shell id; getprop ro.build.version.release
shell ls -l /data/local/tmp
```

## MITRE ATT&CK Mapping

- T1059

## Detailed Summary

One-shot and non-interactive: the command line is written to the shell's stdin, so there is no prompt,
no tty, and no job control - use `pty` for that. On Android this is `/system/bin/sh` (mksh); the agent
picks the first of `/system/bin/sh`, `/bin/sh`, `/bin/bash` that exists.

Output is streamed: whatever the command prints is flushed to Mythic every ~5 seconds, and the task
finishes when the process exits. Remember it is mksh, not bash: no `/dev/tcp`, no `[[ ]]`, no bashisms,
and `netstat` does not exist on Android 9+.
