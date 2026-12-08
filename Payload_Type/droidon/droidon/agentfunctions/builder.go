package agentfunctions

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
	"github.com/MythicMeta/MythicContainer/mythicrpc"
)

const version = "0.1.0"

// ABIs the payload can be built for. Values are the android ABI names so operators see the same
// string they see in `getprop ro.product.cpu.abi`.
const (
	abiArm64  = "arm64-v8a"
	abiArmv7  = "armeabi-v7a"
	abiX8664 = "x86_64"
)

var payloadDefinition = agentstructs.PayloadType{
	Name:                                   payloadName,
	SemVer:                                 version,
	FileExtension:                          "bin",
	Author:                                 "Haicaji",
	SupportedOS:                            []string{supportedOSAndroid},
	Wrapper:                                false,
	CanBeWrappedByTheFollowingPayloadTypes: []string{},
	SupportsDynamicLoading:                 true,
	Description:                            "Android agent that runs from adb shell. No APK needed.",
	SupportedC2Profiles:                    []string{"http"},
	MythicEncryptsData:                     true,
	SupportsMultipleC2InBuild:              true,
	BuildParameters: []agentstructs.BuildParameter{
		{
			Name:          "architecture",
			Description:   "Target CPU ABI (getprop ro.product.cpu.abi).",
			Required:      false,
			DefaultValue:  abiArm64,
			Choices:       []string{abiArm64, abiArmv7, abiX8664},
			ParameterType: agentstructs.BUILD_PARAMETER_TYPE_CHOOSE_ONE,
			UiPosition:    1,
		},
		{
			Name:          "debug",
			Description:   "Print debug logging to stdout/logcat.",
			Required:      false,
			DefaultValue:  false,
			ParameterType: agentstructs.BUILD_PARAMETER_TYPE_BOOLEAN,
			UiPosition:    4,
		},
		{
			Name:          "garble",
			Description:   "Obfuscate the binary with garble (slow).",
			Required:      false,
			DefaultValue:  false,
			ParameterType: agentstructs.BUILD_PARAMETER_TYPE_BOOLEAN,
			UiPosition:    5,
		},
		{
			Name:          "egress_order",
			Description:   "Priority order for egress profiles.",
			Required:      false,
			ParameterType: agentstructs.BUILD_PARAMETER_TYPE_ARRAY,
			DefaultValue:  []string{"http"},
			GroupName:     "egress",
			UiPosition:    6,
		},
		{
			Name:          "egress_failover",
			Description:   "How egress mechanisms rotate once the failover threshold is hit.",
			Required:      false,
			ParameterType: agentstructs.BUILD_PARAMETER_TYPE_CHOOSE_ONE,
			Choices:       []string{"failover"},
			DefaultValue:  "failover",
			GroupName:     "egress",
			UiPosition:    7,
		},
		{
			Name:          "failover_threshold",
			Description:   "How many failed connection attempts cause a rotation.",
			Required:      false,
			ParameterType: agentstructs.BUILD_PARAMETER_TYPE_NUMBER,
			DefaultValue:  10,
			GroupName:     "egress",
			UiPosition:    8,
		},
		{
			Name:          "proxy_bypass",
			Description:   "Ignore HTTP_PROXY/HTTPS_PROXY environment settings on the target.",
			Required:      false,
			DefaultValue:  true,
			ParameterType: agentstructs.BUILD_PARAMETER_TYPE_BOOLEAN,
			GroupName:     "egress",
			UiPosition:    9,
		},
	},
	BuildSteps: []agentstructs.BuildStep{
		{Name: "Configuring", Description: "Resolving ABI/toolchain and building the go command line"},
		{Name: "Garble", Description: "Obfuscating the binary"},
		{Name: "Compiling", Description: "Cross-compiling the agent"},
	},
}

// buildTarget is what we resolved from the operator's build parameters.
type buildTarget struct {
	goos   string
	goarch string
	goarm  string
	abi    string
	suffix string // payload filename suffix
	via    string // human readable explanation of the chosen toolchain
}

// resolveTarget maps an Android ABI onto a go toolchain invocation.
//
// We build everything with CGO_ENABLED=0 on purpose: cgo buys us nothing here (the only real gain
// would be bionic's getaddrinfo for hostnames, and callback_host is required to be an IP), while it
// costs an NDK in the build image, a minimum-API-level knob that can be set wrong, and 4KB-only ELF
// alignment unless explicitly bumped. Verified against go1.24:
//   - GOOS=android/arm64 with cgo off works: the internal linker emits a PIE with interpreter
//     /system/bin/linker64, no DT_NEEDED, and 64KB LOAD alignment (so it also loads on 16KB kernels).
//   - GOOS=android/{arm,amd64,386} with cgo off fails with "requires external (cgo) linking", so those
//     ABIs get a static linux ELF instead, which the Android kernel runs just fine.
func resolveTarget(abi string) (buildTarget, error) {
	goarch := map[string]string{abiArm64: "arm64", abiArmv7: "arm", abiX8664: "amd64"}
	goarm := map[string]string{abiArm64: "", abiArmv7: "7", abiX8664: ""}

	arch, ok := goarch[abi]
	if !ok {
		return buildTarget{}, fmt.Errorf("unsupported architecture %q", abi)
	}
	t := buildTarget{goarch: arch, goarm: goarm[abi], abi: abi, suffix: abi}

	if abi == abiArm64 {
		t.goos = "android"
		t.via = "GOOS=android (internal linker, PIE, no NDK)"
		return t, nil
	}
	t.goos = "linux"
	t.via = "GOOS=linux static ELF (android/" + arch + " cannot be linked without cgo)"
	return t, nil
}

// stampProfile turns one selected C2 profile into the ldflag pair the agent's profile init() expects:
// a base64-encoded JSON blob with every parameter the C2 profile defines.
func stampProfile(profile agentstructs.PayloadBuildC2Profile) (string, []string, error) {
	initialConfig := make(map[string]interface{})
	for _, key := range profile.GetArgNames() {
		switch key {
		case "AESPSK":
			cryptoVal, err := profile.GetCryptoArg(key)
			if err != nil {
				return "", nil, fmt.Errorf("key %s: %w", key, err)
			}
			initialConfig[key] = cryptoVal.EncKey
		case "headers":
			headers, err := profile.GetDictionaryArg(key)
			if err != nil {
				return "", nil, fmt.Errorf("key %s: %w", key, err)
			}
			initialConfig[key] = headers
		case "callback_jitter", "callback_interval", "callback_port", "port", "failover_threshold":
			if val, err := profile.GetNumberArg(key); err == nil {
				initialConfig[key] = int(val)
			} else if stringVal, err := profile.GetStringArg(key); err == nil {
				intVal, _ := strconv.Atoi(stringVal)
				initialConfig[key] = intVal
			}
		case "encrypted_exchange_check", "localhost_only":
			if val, err := profile.GetBooleanArg(key); err == nil {
				initialConfig[key] = val
			}
		case "callback_domains", "domains":
			if val, err := profile.GetArrayArg(key); err == nil {
				initialConfig[key] = val
			}
		default:
			strVal, err := profile.GetStringArg(key)
			if err != nil {
				continue
			}
			if key == "proxy_port" {
				intVal, _ := strconv.Atoi(strVal)
				initialConfig[key] = intVal
			} else if key == "proxy_bypass" {
				initialConfig[key] = strings.EqualFold(strVal, "true")
			} else if key == "killdate" {
				// The http profile default is "365" (days), which is not a date; refuse to guess one.
				if _, err := time.Parse("2006-01-02", strVal); err != nil {
					return "", nil, fmt.Errorf("c2 profile %s: killdate %q is not YYYY-MM-DD, set a kill date in the profile", profile.Name, strVal)
				}
				initialConfig[key] = strVal
			} else {
				initialConfig[key] = strVal
			}
		}
	}
	configBytes, err := json.Marshal(initialConfig)
	if err != nil {
		return "", nil, err
	}
	logLine := fmt.Sprintf("%s's config:\n%s\n", profile.Name, string(configBytes))
	ldFlags := []string{"-X", fmt.Sprintf("'%s/pkg/profiles.%s_initial_config=%s'",
		repoPath, profile.Name, base64.StdEncoding.EncodeToString(configBytes))}
	return logLine, ldFlags, nil
}

func build(payloadBuildMsg agentstructs.PayloadBuildMessage) agentstructs.PayloadBuildResponse {
	response := agentstructs.PayloadBuildResponse{
		PayloadUUID:        payloadBuildMsg.PayloadUUID,
		Success:            false,
		UpdatedCommandList: &payloadBuildMsg.CommandList,
	}
	if len(payloadBuildMsg.C2Profiles) == 0 {
		response.BuildStdErr = "Failed to build - must select at least one C2 Profile"
		return response
	}
	if payloadBuildMsg.SelectedOS != supportedOSAndroid {
		msg := fmt.Sprintf("droidon only builds for Android, got %q", payloadBuildMsg.SelectedOS)
		respondBuildStep(response, "Configuring", false, msg)
		response.BuildStdErr = msg
		return response
	}

	arch, err := payloadBuildMsg.BuildParameters.GetChooseOneArg("architecture")
	if err != nil {
		response.BuildStdErr = err.Error()
		return response
	}
	debug, _ := payloadBuildMsg.BuildParameters.GetBooleanArg("debug")
	garble, _ := payloadBuildMsg.BuildParameters.GetBooleanArg("garble")
	proxyBypass, _ := payloadBuildMsg.BuildParameters.GetBooleanArg("proxy_bypass")
	failoverThreshold, _ := payloadBuildMsg.BuildParameters.GetNumberArg("failover_threshold")
	egressOrder, err := payloadBuildMsg.BuildParameters.GetArrayArg("egress_order")
	if err != nil {
		response.BuildStdErr = err.Error()
		return response
	}
	egressFailover, err := payloadBuildMsg.BuildParameters.GetChooseOneArg("egress_failover")
	if err != nil {
		response.BuildStdErr = err.Error()
		return response
	}

	target, err := resolveTarget(arch)
	if err != nil {
		response.BuildStdErr = err.Error()
		respondBuildStep(response, "Configuring", false, err.Error())
		return response
	}

	// ldflags: same shape as poseidon - everything the agent needs to know is stamped in as a string.
	ldflags := []string{"-s", "-w", "-buildid=", "-X", fmt.Sprintf("'%s/pkg/profiles.UUID=%s'", repoPath, payloadBuildMsg.PayloadUUID)}
	ldflags = append(ldflags,
		"-X", fmt.Sprintf("'%s/pkg/utils.debugString=%v'", repoPath, debug),
		"-X", fmt.Sprintf("'%s/pkg/profiles.egress_failover=%s'", repoPath, egressFailover),
		"-X", fmt.Sprintf("'%s/pkg/profiles.failedConnectionCountThresholdString=%d'", repoPath, int(failoverThreshold)),
		"-X", fmt.Sprintf("'%s/pkg/profiles.proxy_bypass=%v'", repoPath, proxyBypass),
	)
	egressBytes, err := json.Marshal(egressOrder)
	if err != nil {
		response.BuildStdErr = err.Error()
		return response
	}
	ldflags = append(ldflags, "-X", fmt.Sprintf("'%s/pkg/profiles.egress_order=%s'",
		repoPath, base64.StdEncoding.EncodeToString(egressBytes)))

	configLog := ""
	for _, profile := range payloadBuildMsg.C2Profiles {
		if !strings.EqualFold(profile.Name, "http") {
			response.BuildStdErr = fmt.Sprintf("C2 profile %q is not supported by droidon", profile.Name)
			return response
		}
		configBytes, profileLdFlags, err := stampProfile(profile)
		if err != nil {
			response.BuildStdErr = err.Error()
			return response
		}
		configLog += configBytes
		ldflags = append(ldflags, profileLdFlags...)
	}

	tags := []string{}
	for _, profile := range payloadBuildMsg.C2Profiles {
		tags = append(tags, profile.Name)
	}
	tags = append(tags, payloadBuildMsg.CommandList...)

	env := append(os.Environ(), "CGO_ENABLED=0", "GOOS="+target.goos, "GOARCH="+target.goarch)
	if target.goarm != "" {
		env = append(env, "GOARM="+target.goarm)
	}

	payloadNameOut := fmt.Sprintf("%s-android-%s", payloadBuildMsg.PayloadUUID, target.suffix)
	outputPath := "/build/" + payloadNameOut

	commandExec := []string{"go", "build"}
	if garble {
		// -debug would print the -X flags, AES key included, into the build log.
		commandExec = []string{"garble", "-tiny", "-literals", "-seed", "random", "build"}
	}
	commandExec = append(commandExec,
		"-tags", strings.Join(tags, ","),
		"-ldflags", strings.Join(ldflags, " "),
		"-o", outputPath)

	respondBuildStep(response, "Configuring", true, fmt.Sprintf(
		"ABI: %s\nToolchain: %s\nTags: %s\nEnv: %s\nCmd: %s\n%s",
		target.abi, target.via, strings.Join(tags, ","), env[len(os.Environ()):],
		strings.Join(commandExec, " "), configLog))
	if garble {
		respondBuildStep(response, "Garble", true, "Using garble -tiny -literals -seed random")
	} else {
		respondBuildStep(response, "Garble", true, "Skipped garble")
	}

	cmd := exec.Command(commandExec[0], commandExec[1:]...)
	cmd.Env = env
	cmd.Dir = "./droidon/agent_code/"
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		respondBuildStep(response, "Compiling", false, stderr.String()+"\n"+err.Error())
		response.BuildStdErr += stderr.String() + "\n" + err.Error()
		response.BuildStdOut += stdout.String()
		return response
	}
	respondBuildStep(response, "Compiling", true, "Successfully built "+payloadNameOut)

	payloadBytes, err := os.ReadFile(outputPath)
	if err != nil {
		response.BuildStdErr += err.Error()
		return response
	}
	response.Payload = &payloadBytes
	response.Success = true
	response.BuildMessage = "Successfully built " + target.abi + " payload"
	response.BuildStdOut += stdout.String()
	return response
}

func respondBuildStep(response agentstructs.PayloadBuildResponse, name string, success bool, stdout string) {
	mythicrpc.SendMythicRPCPayloadUpdateBuildStep(mythicrpc.MythicRPCPayloadUpdateBuildStepMessage{
		PayloadUUID: response.PayloadUUID,
		StepName:    name,
		StepSuccess: success,
		StepStdout:  stdout,
	})
}

// Initialize registers the payload type with Mythic.
func Initialize() {
	agentstructs.AllPayloadData.Get(payloadName).AddPayloadDefinition(payloadDefinition)
	agentstructs.AllPayloadData.Get(payloadName).AddBuildFunction(build)
	agentstructs.AllPayloadData.Get(payloadName).AddIcon(filepath.Join(".", "droidon", "agentfunctions", "droidon.svg"))
}
