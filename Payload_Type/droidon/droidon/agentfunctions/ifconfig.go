package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "ifconfig",
		Description:         "List the IP addresses of the device",
		HelpString:          "ifconfig",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1016"},
		SupportedUIFeatures: []string{},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: true,
			CommandIsBuiltin:   false,
		},
		TaskFunctionParseArgString:     noopParseArgs,
		TaskFunctionParseArgDictionary: noopParseDictArgs,
		TaskFunctionCreateTasking:      passArgsToAgent,
	})
}
