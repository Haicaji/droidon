package main

import (
	"github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pkg/profiles"
	"github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pkg/responses"
	"github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pkg/tasks"
	"github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pkg/utils/files"
	"github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pkg/utils/p2p"
)

func main() {
	// initialize egress and bind profiles - needs to send edges messages and alerts outside direct tasking
	profiles.Initialize()
	// initialize tasking related goroutines
	tasks.Initialize()
	// initialize responses to listen for messages going out to Mythic.
	// To prevent a circular dependency, we need to pass in profile's GetPushChannel function
	responses.Initialize(profiles.GetPushChannel)
	// start goroutines to listen for file transfer requests from tasks
	files.Initialize()
	// start goroutines to handle P2P for egress agents
	p2p.Initialize()
	// start running egress profiles - this blocks forever, so no need for a main loop
	go profiles.Start()
	select {}
}
