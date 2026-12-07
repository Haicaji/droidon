# Everything the agent needs to know at runtime is stamped in with -X. Copy these values out of the
# blue (i) icon on the Payloads page after building (or half-building) inside Mythic.
HTTP_UUID=0d1b0c8a-1111-2222-3333-444455556666
HTTP_AGENT_CONFIG_FILE=test_agent_config_http.json
HTTP_CONFIG=$(shell base64 < ${HTTP_AGENT_CONFIG_FILE} | tr -d '\n')

EGRESS_ORDER=$(shell printf '["http"]' | base64 | tr -d '\n')
EGRESS_FAILOVER=failover
FAILOVER_THRESHOLD=10
DEBUG=true

BINARY_NAME=droidon
C2_HTTP=http

# Which commands to compile in. Mirrors what Mythic passes as build tags; "debug" would include all.
COMMANDS=shell,ls,cat,pwd,cd,upload,download,ps,ifconfig,getuser,sleep,print_c2
REPO=github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code

LDFLAGS=-s -w -buildid= \
 -X '${REPO}/pkg/profiles.UUID=${HTTP_UUID}' \
 -X '${REPO}/pkg/profiles.egress_order=${EGRESS_ORDER}' \
 -X '${REPO}/pkg/profiles.egress_failover=${EGRESS_FAILOVER}' \
 -X '${REPO}/pkg/profiles.failedConnectionCountThresholdString=${FAILOVER_THRESHOLD}' \
 -X '${REPO}/pkg/utils.debugString=${DEBUG}' \
 -X '${REPO}/pkg/profiles.${C2_HTTP}_initial_config=${HTTP_CONFIG}'

BUILD_TAGS=${C2_HTTP},${COMMANDS}

# arm64 is the only ABI Go can link as a real Android PIE without cgo.
build_arm64:
	CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build \
	  -tags="${BUILD_TAGS}" -ldflags="${LDFLAGS}" \
	  -o ${BINARY_NAME}_arm64-v8a .

# GOOS=android cannot link 32-bit without cgo, so these two are static linux ELFs.
build_armv7:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build \
	  -tags="${BUILD_TAGS}" -ldflags="${LDFLAGS}" \
	  -o ${BINARY_NAME}_armeabi-v7a .

build_x86_64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
	  -tags="${BUILD_TAGS}" -ldflags="${LDFLAGS}" \
	  -o ${BINARY_NAME}_x86_64 .

build_all: build_arm64 build_armv7 build_x86_64

# convenience for a device that is already plugged in
push_arm64: build_arm64
	adb push ${BINARY_NAME}_arm64-v8a /data/local/tmp/${BINARY_NAME}
	adb shell chmod 755 /data/local/tmp/${BINARY_NAME}
	@echo "run it with: adb shell /data/local/tmp/${BINARY_NAME}"

clean:
	rm -f ${BINARY_NAME}_arm64-v8a ${BINARY_NAME}_armeabi-v7a ${BINARY_NAME}_x86_64
