+++
title = "pty"
chapter = false
weight = 112
hidden = false
+++

## Summary
Open an interactive shell over a pty.

- Needs Admin: False
- Version: 1
- Author: Haicaji

### Arguments
#### program_path

- Description: program to run behind the pty
- Required Value: False
- Default Value: /system/bin/sh



## Usage

```
pty
pty   (program_path: /system/bin/sh)
```

## MITRE ATT&CK Mapping

- T1059

## Detailed Summary

This is the interactive one: the agent opens `/dev/ptmx`, makes the slave the child's controlling
terminal (`setsid` + `TIOCSCTTY`) and bridges the master to Mythic's interactive task channel. You get a
real prompt (`<host>:<cwd> $`), job control, ctrl-c, and programs that insist on a tty (`su`, `top`,
`vi`).

Key details:

- The terminal starts at 80x30, `TERM=xterm-256color`, and
  `PATH=/system/bin:/system/xbin:/vendor/bin:/product/bin`.
- Input is buffered output-wise: the agent flushes to Mythic about once a second.
- Ctrl-C, tab, backspace and the other control codes are real control bytes, so a busy command really
  gets `SIGINT` (the shell reports exit status 130).
- The task stays `agent processing` for as long as the session is open - that is expected, not a hang.

Driving it from a script instead of the UI needs three extra tasking fields; without them Mythic drops
the message silently:

```
parent_task_id: <id of the pty task>
is_interactive_task: true
tasking_location: "interactive"
interactive_task_type: 0   # typed input
interactive_task_type: 3   # close the session
interactive_task_type: 7   # ctrl-c (13 tab, 12 backspace, 4 escape)
```
