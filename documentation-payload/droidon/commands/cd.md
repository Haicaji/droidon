+++
title = "cd"
chapter = false
weight = 101
hidden = false
+++

## Summary
Change the agent's working directory.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### path

- Description: directory to change into
- Required Value: True
- Default Value: None



## Usage

```
cd /data/local/tmp
cd /sdcard/Download
```

## MITRE ATT&CK Mapping

- T1083

## Detailed Summary

Only absolute paths are reliable on Android: `os.UserHomeDir()` fails because there is no `HOME`, so
`~/foo` degrades to a relative path. On success the agent reports the new cwd back to Mythic, which
updates the callback's `cwd`.
