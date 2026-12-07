package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "getuser",
		Description:         "Get information about the current user",
		HelpString:          "getuser",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1033"},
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
