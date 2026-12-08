+++
title = "jobs"
chapter = false
weight = 107
hidden = false
+++

## Summary
List background jobs.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
This command has no arguments.


## Usage

```
jobs
```

## MITRE ATT&CK Mapping

- None

## Detailed Summary

Builtin. Prints a JSON array of `{command, id, parameters}` for everything still running, which is the
input for `jobkill`. `jobs` itself is filtered out of the listing.
