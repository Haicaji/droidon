package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "jobs",
		Description:         "List background jobs that can be killed",
		HelpString:          "jobs",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{},
		SupportedUIFeatures: []string{},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: false,
			CommandIsBuiltin:   true,
		},
		TaskFunctionParseArgString:     noopParseArgs,
		TaskFunctionParseArgDictionary: noopParseDictArgs,
		TaskFunctionCreateTasking:      passArgsToAgent,
	})
}
