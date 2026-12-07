package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

const payloadName = "droidon"

// supportedOSAndroid is not one of Mythic's SUPPORTED_OS_* constants, but the build page renders
// whatever strings the payload type declares, so this is what makes "Android" appear in the dropdown.
// droidon builds for nothing else.
const supportedOSAndroid = "Android"

// repoPath is the go module path of the agent, used with -X ldflags to stamp configuration in.
const repoPath = "github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code"

// addCommand registers a command for this payload type.
//
// SupportedOS stays empty on purpose: Mythic treats an empty list as "every OS", and drops a command
// from a payload build when the command's list does not contain the selected OS. Listing "Linux" here
// made Mythic silently strip every command from the Android build.
func addCommand(command agentstructs.Command) {
	command.CommandAttributes.SupportedOS = []string{}
	agentstructs.AllPayloadData.Get(payloadName).AddCommand(command)
}

// noopParseArgs is the parser for commands that take no arguments.
func noopParseArgs(_ *agentstructs.PTTaskMessageArgsData, _ string) error {
	return nil
}

// noopParseDictArgs is the dictionary parser for commands that take no arguments.
func noopParseDictArgs(_ *agentstructs.PTTaskMessageArgsData, _ map[string]interface{}) error {
	return nil
}

// passArgsToAgent is the tasking function for commands that simply forward task.Params.
func passArgsToAgent(taskData *agentstructs.PTTaskMessageAllData) agentstructs.PTTaskCreateTaskingMessageResponse {
	return agentstructs.PTTaskCreateTaskingMessageResponse{
		Success: true,
		TaskID:  taskData.Task.ID,
	}
}
