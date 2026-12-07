package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "ps",
		Description:         "List processes by walking /proc. On Android 10+ other apps' data is hidden unless you're root.",
		HelpString:          "ps [regex filter]",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1057"},
		SupportedUIFeatures: []string{"process_browser:list"},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: true,
		},
		CommandParameters: []agentstructs.CommandParameter{
			{
				Name:             "regex_filter",
				CLIName:          "regex_filter",
				ModalDisplayName: "Regex Filter",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_STRING,
				Description:      "Regular expression to limit which processes are returned",
				DefaultValue:     "",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: false},
				},
			},
		},
		TaskFunctionCreateTasking:      passArgsToAgent,
		TaskFunctionParseArgDictionary: func(args *agentstructs.PTTaskMessageArgsData, input map[string]interface{}) error {
			return args.LoadArgsFromDictionary(input)
		},
		TaskFunctionParseArgString: func(args *agentstructs.PTTaskMessageArgsData, input string) error {
			if input == "" {
				return nil
			}
			return args.LoadArgsFromJSONString(input)
		},
	})
}

