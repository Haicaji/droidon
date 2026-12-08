+++
title = "getuser"
chapter = false
weight = 104
hidden = false
+++

## Summary
Show the uid/gid and username the agent is running as.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
This command has no arguments.


## Usage

```
getuser
```

## MITRE ATT&CK Mapping

- T1033

## Detailed Summary

Returns `{uid, gid, username, name, homedir}`. Android has no useful `/etc/passwd`, so `name` and
`homedir` are usually empty; uid 0 is reported as `root` and uid 2000 as `shell` (adb), everything else
falls back to `uid=N`. If the effective user differs from the callback's user, Mythic's impersonation
context is updated.
