+++
title = "ps"
chapter = false
weight = 111
hidden = false
+++

## Summary
List processes by walking /proc.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### regex_filter

- Description: regular expression to filter process names
- Required Value: False
- Default Value: None



## Usage

```
ps
ps   (regex_filter: 'init|zygote')
```

## MITRE ATT&CK Mapping

- T1057

## Detailed Summary

Reads `/proc/<pid>/stat` and `/proc/<pid>/status` directly; the owner is mapped from the `Uid:` line
(0 = root, 1000 = system, 2000 = shell, otherwise `uid=N`). Processes that cannot be read are skipped,
which is why a non-root agent on Android 10+ sees far fewer processes than `adb shell ps -A` under root.
Returns Mythic's standard `processes` array, so the process browser and `process_browser:list` work.
