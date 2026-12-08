+++
title = "jobkill"
chapter = false
weight = 106
hidden = false
+++

## Summary
Stop a background job.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### job_id

- Description: the `id` value printed by `jobs` (the agent-side task UUID, not the Mythic display id)
- Required Value: True
- Default Value: None



## Usage

```
jobs
jobkill 5f2b1c9e-...
```

## MITRE ATT&CK Mapping

- None

## Detailed Summary

Builtin. It only sets the job's stop flag - a command that never checks it (blocked in a syscall, a
long `shell` pipeline) keeps running until it finishes. `ps`, `portscan`, `pty` and `rpfwd` do check it.
