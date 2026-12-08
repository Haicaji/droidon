+++
title = "Commands"
chapter = true
weight = 15
pre = "<b>2. </b>"
+++

## Command List

Commands are compiled in based on the build tags Mythic passes at build time, so a command you do not
select is not present in the binary at all. `exit`, `jobs` and `jobkill` are builtin and always ship.

| Command | Description |
|---|---|
| `cat` | Read a file and return its contents |
| `cd` | Change the working directory |
| `download` | Download a file from the device |
| `exit` | Stop the agent process |
| `getuser` | Show uid/gid and username |
| `ifconfig` | List the device IP addresses |
| `jobkill` | Stop a background job |
| `jobs` | List background jobs |
| `ls` | List a directory (file browser aware) |
| `portscan` | Scan hosts/CIDRs for open TCP ports |
| `print_c2` | Dump the compiled-in C2 configuration |
| `ps` | List processes from /proc |
| `pty` | Interactive shell over a pty |
| `pwd` | Print the working directory |
| `rpfwd` | Reverse port forward (device listens, Mythic dials) |
| `shell` | Run a command through `/system/bin/sh` |
| `sleep` | Update interval, jitter and backoff |
| `socks` | SOCKS5 proxy that exits through the device |
| `upload` | Write a file from Mythic to the device |

## Notes That Apply Everywhere

- **Tasking fields are per command.** A command whose arguments are parsed as JSON needs the parameters
  as a JSON object (the UI does this for you); a command that takes a raw command line (like `shell`)
  needs the plain string.
- **Everything runs in its own goroutine.** There is no output ordering guarantee between tasks.
- **Latency is one sleep interval per hop.** Anything that relays traffic (`socks`, `rpfwd`) costs at
  least one `callback_interval` per direction, so lower it while pivoting and raise it afterwards.
- **Android is mksh, not bash.** `/dev/tcp`, `[[ ]]` and friends are unavailable, and `netstat` was
  removed in Android 9.
- **Non-root is different.** Other apps' `/proc` entries, `/data/data`, ports below 1024 and any
  persistence mechanism need root; the agent detects this at runtime rather than build time.
