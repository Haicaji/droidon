// Package functions implements all of the platform-specific information gathering needed for checkins.
//
// Unlike poseidon, this file has NO cgo. Everything is either stdlib or /proc, so the agent can be
// built with CGO_ENABLED=0 for Android (no NDK required on arm64).
package functions

import (
	"fmt"
	"net"
	"os"
	"os/user"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// GetCurrentIPAddress returns all of the non-loopback IP addresses on the host
func GetCurrentIPAddress() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return []string{"127.0.0.1"}
	}
	ipAddresses := make([]string, 0, len(addrs))
	for _, address := range addrs {
		ipnet, ok := address.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		ipAddresses = append(ipAddresses, ipnet.IP.String())
	}
	if len(ipAddresses) == 0 {
		return []string{"127.0.0.1"}
	}
	sort.Strings(ipAddresses)
	return ipAddresses
}

// SliceContains returns whether check is in source
func SliceContains[V string | int](source []V, check V) bool {
	for _, v := range source {
		if check == v {
			return true
		}
	}
	return false
}

// IsElevated reports whether we're running as root. Android's adb shell is uid 2000, root is uid 0.
func IsElevated() bool {
	return os.Geteuid() == 0
}

// GetArchitecture returns the GOARCH this binary was built for
func GetArchitecture() string {
	return runtime.GOARCH
}

// GetDomain returns the AD domain. Always empty on Android.
func GetDomain() string {
	return ""
}

// GetOS returns a multi-line string of uname information, matching what Mythic displays
func GetOS() string {
	uname := readUname()
	if uname == "" {
		uname = runtime.GOOS
	}
	if androidRelease := prop("ro.build.version.release"); androidRelease != "" {
		uname += "\nAndroid " + androidRelease + " (SDK " + prop("ro.build.version.sdk") + ")"
	}
	return uname
}

// GetProcessName returns the full path to the running binary
func GetProcessName() string {
	if proc, err := os.Executable(); err == nil {
		return proc
	}
	return os.Args[0]
}

// GetUser returns the username for the current euid.
// Android has no usable /etc/passwd, so fall back to "root"/"shell"/uid.
func GetUser() string {
	return userName(os.Geteuid())
}

// GetEffectiveUser returns the username for the effective uid
func GetEffectiveUser() string {
	return userName(os.Geteuid())
}

func userName(uid int) string {
	if uid == 0 {
		return "root"
	}
	if uid == 2000 {
		return "shell"
	}
	if u, err := user.LookupId(strconv.Itoa(uid)); err == nil {
		return u.Username
	}
	return fmt.Sprintf("uid=%d", uid)
}

// GetPID returns the current process id
func GetPID() int {
	return os.Getpid()
}

// GetHostname returns the device hostname. On Android this is normally "localhost".
func GetHostname() string {
	if hostname, err := os.Hostname(); err == nil {
		return hostname
	}
	return prop("net.hostname")
}

// GetCwd returns the current working directory
func GetCwd() string {
	if cwd, err := os.Getwd(); err == nil {
		return cwd
	}
	return "/"
}

// UINT32ByteCountDecimal converts a byte count into a human readable string
func UINT32ByteCountDecimal(b uint32) string {
	const unit = 1000
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint32(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "kMGTPE"[exp])
}

// readUname pulls the same five fields unix.Uname() gives, straight out of /proc.
// Avoids needing golang.org/x/sys, keeping the agent dependency-free.
func readUname() string {
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return ""
	}
	release := strings.TrimSpace(string(data))
	fields := []string{runtime.GOOS, GetHostname(), release, "", runtime.GOARCH}
	if version, err := os.ReadFile("/proc/version"); err == nil {
		fields[3] = strings.TrimSpace(string(version))
	}
	return strings.Join(fields, "\n")
}

// prop reads an Android system property through getprop. Returns "" if unavailable.
func prop(name string) string {
	data, err := os.ReadFile("/system/build.prop")
	if err != nil {
		return ""
	}
	prefix := name + "="
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return strings.TrimPrefix(line, prefix)
		}
	}
	return ""
}
