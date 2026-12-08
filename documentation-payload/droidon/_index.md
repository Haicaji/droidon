+++
title = "droidon"
chapter = false
weight = 5
+++
## Summary

droidon is a Golang agent for Android. It is **not** an APK: the payload is a plain binary that you copy
to the device and run from a shell.

The build page lists it under **Android** only.

### Highlighted Agent Features

- Runs from `/data/local/tmp` with `adb shell` (uid 2000), no root required
- Pure Go build (`CGO_ENABLED=0`), no NDK, no bionic dependency - the agent module has no third-party imports
- PIE binary with a 64KB `LOAD` alignment, so it also loads on 16KB page kernels (Android 15+)
- HTTP C2 with optional AES-256-CBC + HMAC-SHA256 and EKE key exchange
- Multiple egress profiles with failover and killdate
- Interactive shell over a real pty (`pty`), with job control and ctrl-c
- Pivoting both ways: `socks` (proxy into the device's network) and `rpfwd` (device-side listener)
- Port scanning from the device (`portscan`), file browser and process browser
- Chunked file transfer up and down (`upload` / `download`)

### Compilation Information

There is no cross compiler involved: `go build` with `CGO_ENABLED=0` is enough.

| ABI | Toolchain | Notes |
|---|---|---|
| `arm64-v8a` | `GOOS=android GOARCH=arm64` | Default. Go's internal linker emits the Android PIE itself. |
| `armeabi-v7a` | `GOOS=linux GOARCH=arm GOARM=7` | `GOOS=android` cannot link 32-bit without cgo, so this is a static linux ELF, which the Android kernel runs fine. |
| `x86_64` | `GOOS=linux GOARCH=amd64` | Emulators, same reason as above. |

**`callback_host` must be an IP, not a hostname.** Without cgo the agent uses the pure Go resolver,
which on Android only reads `/system/etc/resolv.conf` (usually just `8.8.8.8`) and does not follow
network changes.

### Usage

```
adb push <payload> /data/local/tmp/droidon
adb shell chmod 755 /data/local/tmp/droidon
adb shell /data/local/tmp/droidon
```

`/data/local/tmp` is the only convenient directory Android allows you to execute from.

### Limitations

- No APK means no Java APIs: no clipboard, notifications, screenshots, or keylogging.
- Persistence needs root (`/data/adb/service.d`); there is no `BroadcastReceiver` to abuse.
- `shell` runs `/system/bin/sh` (mksh), not bash. `netstat` does not exist on Android 9+.
- Non-root agents cannot read `/proc` entries or `/data/data` of other apps; `ps` skips what it cannot
  read instead of failing.
- Panics go to logcat, not stderr: `adb logcat | grep Go`.

## Authors

- Haicaji
