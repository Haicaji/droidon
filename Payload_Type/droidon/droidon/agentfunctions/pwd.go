package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "pwd",
		Description:         "Print the current working directory",
		HelpString:          "pwd",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1083"},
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
