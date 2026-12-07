package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "cat",
		Description:         "Read a file and return its contents.",
		HelpString:          "cat [path]",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1005"},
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
