package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "exit",
		Description:         "Stop the agent and kill the process",
		HelpString:          "exit",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{},
		SupportedUIFeatures: []string{"callback_table:exit"},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: false,
			CommandIsBuiltin:   true,
		},
		TaskFunctionParseArgString:     noopParseArgs,
		TaskFunctionParseArgDictionary: noopParseDictArgs,
		TaskFunctionCreateTasking:      passArgsToAgent,
	})
}
