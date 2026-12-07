BINARY_NAME?=main

# Mythic bind-mounts InstalledServices/<payload> over /Mythic at runtime, which shadows whatever the
# image built. So the binary is stashed at / during build and copied back in on run (same trick as
# poseidon's Makefile).
build:
	go mod download
	CGO_ENABLED=0 go build -o ${BINARY_NAME} .
	cp ${BINARY_NAME} /
	cd ./droidon/agent_code && go mod download

run:
	cp /${BINARY_NAME} .
	./${BINARY_NAME}
