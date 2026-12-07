+++
title = "Commands"
chapter = true
weight = 20
pre = "<b>2. </b>"
+++

## Command List

Commands are compiled in based on the build tags Mythic passes at build time, so an unselected
command is not present in the binary at all. `exit`, `jobs` and `jobkill` are builtin.

| Command | Description |
|---|---|
| `cat` | Read a file and return its contents |
| `cd` | Change the working directory |
| `download` | Download a file from the device |
| `exit` | Kill the agent |
| `getuser` | Show the current uid/gid and username |
| `ifconfig` | List the device IP addresses |
| `jobkill` | Kill a background job |
| `jobs` | List background jobs |
| `ls` | List a directory (file browser aware) |
| `print_c2` | Print the compiled-in C2 profiles and their config |
| `ps` | List processes from /proc |
| `pwd` | Print the working directory |
| `shell` | Run a command through `/system/bin/sh` |
| `sleep` | Update interval, jitter, and backoff |
| `upload` | Write a file from Mythic to the device |
