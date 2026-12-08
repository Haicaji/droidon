+++
title = "exit"
chapter = false
weight = 103
hidden = false
+++

## Summary
Stop the agent process.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
This command has no arguments.


## Usage

```
exit
```

## MITRE ATT&CK Mapping

- None

## Detailed Summary

Builtin: registered in `pkg/tasks`, so it cannot be removed from a build even if the operator does not
select it. It calls `os.Exit(0)` - no cleanup, no goodbye message. Remove the binary/process some other
way if you want it to look normal.
