+++
title = "cat"
chapter = false
weight = 100
hidden = false
+++

## Summary
Read a file and return its contents over the C2 channel.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### path

- Description: path to the file (no quotes needed)
- Required Value: True
- Default Value: None



## Usage

```
cat /data/local/tmp/notes.txt
```

## MITRE ATT&CK Mapping

- T1005

## Detailed Summary

Files larger than 5 x 512000 bytes are rejected with `File size > 5MB, please download instead`.
Use `download` for anything bigger - it chunks the file and lands it in Mythic's file store.
