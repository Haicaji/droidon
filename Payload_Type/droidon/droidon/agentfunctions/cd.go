package agentfunctions

import (
	"fmt"

	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "cd",
		Description:         "Change the working directory. Relative paths are resolved from the current directory.",
		HelpString:          "cd [path]",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1083"},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: true,
		},
		TaskFunctionParseArgString:     noopParseArgs,
		TaskFunctionParseArgDictionary: noopParseDictArgs,
		TaskFunctionCreateTasking: func(taskData *agentstructs.PTTaskMessageAllData) agentstructs.PTTaskCreateTaskingMessageResponse {
			response := passArgsToAgent(taskData)
			displayParams := fmt.Sprintf("cd %s", taskData.Args.GetCommandLine())
			response.DisplayParams = &displayParams
			return response
		},
	})
}
