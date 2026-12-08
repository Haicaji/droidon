+++
title = "upload"
chapter = false
weight = 118
hidden = false
+++

## Summary
Write a file from Mythic to the device.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### file_id

- Description: file registered in Mythic (upload it on the Payloads/Files page first)
- Required Value: True
- Default Value: None

#### remote_path

- Description: where to write it, e.g. /data/local/tmp/tool
- Required Value: True
- Default Value: None

#### overwrite

- Description: replace the destination if it exists
- Required Value: False
- Default Value: false



## Usage

```
upload   (file_id: a73dd81a-..., remote_path: /data/local/tmp/tool, overwrite: true)
```

## MITRE ATT&CK Mapping

- T1105

## Detailed Summary

Pulls the file from Mythic in 512000-byte chunks - one chunk per C2 poll - and reports progress as
`Uploaded 3/14 Chunks...`, then `Uploaded 7143741 bytes to /data/local/tmp/tool`. Verify with a hash
before executing it: the agent does not check md5 for you.

Remember that `/data/local/tmp` is the only convenient directory Android lets you `exec` from; files
written under `/sdcard` are readable but not executable.
