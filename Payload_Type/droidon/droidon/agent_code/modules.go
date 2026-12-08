package main

// Command packages register themselves into taskRegistrar from their init().
// Each one has a blank.go behind //go:build !<name> so that a build without the tag still links.
import (
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/cat"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/cd"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/download"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/getuser"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/ifconfig"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/ls"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/print_c2"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/portscan"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pty"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/rpfwd"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/ps"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pwd"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/shell"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/sleep"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/socks"
	_ "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/upload"
)
