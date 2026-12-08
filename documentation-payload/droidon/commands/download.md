+++
title = "download"
chapter = false
weight = 102
hidden = false
+++

## Summary
Download a file from the device to Mythic.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### path

- Description: path to the file on the device
- Required Value: True
- Default Value: None



## Usage

```
download /data/local/tmp/droidon
download /sdcard/DCIM/Camera/IMG_0001.jpg
```

## MITRE ATT&CK Mapping

- T1020
- T1030
- T1041

## Detailed Summary

The file is split into 512000-byte chunks and pushed up one chunk per C2 poll, so progress is shown as
`Downloading 3/14 Chunks...` and finishes with `Finished Downloading`. The assembled file shows up in
Mythic's file store with md5/sha1/size calculated server-side - verify it before trusting it.
Also wired to the file browser, so clicking a file there sends the same command.
