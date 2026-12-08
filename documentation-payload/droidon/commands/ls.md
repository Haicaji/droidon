+++
title = "ls"
chapter = false
weight = 108
hidden = false
+++

## Summary
List a directory, one file-browser object per path.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### path

- Description: directory to list
- Required Value: False
- Default Value: `.`

#### depth

- Description: recurse this many levels
- Required Value: False
- Default Value: 1

#### host

- Description: reserved; only localhost is supported
- Required Value: False
- Default Value: None



## Usage

```
ls
ls /sdcard/Download
or from the file browser UI
```

## MITRE ATT&CK Mapping

- T1083

## Detailed Summary

Returns the same `file_browser` structure Mythic's file browser renders: name, size, permissions
(uid/gid/mode string), access/modify time in milliseconds, symlink target, and one nested entry per
child. Access time comes from `statx`/`Stat_t` and is often 0 on filesystems mounted with `noatime`.
Non-root agents cannot list other apps' data directories, and `/proc` entries of kernel threads are
skipped rather than failing the whole listing.
