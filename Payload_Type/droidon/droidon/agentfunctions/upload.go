package agentfunctions

import (
	"fmt"

	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "upload",
		Description:         "Write a file from Mythic to the device.",
		HelpString:          "upload",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1105"},
		SupportedUIFeatures: []string{"file_browser:upload"},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: true,
		},
		CommandParameters: []agentstructs.CommandParameter{
			{
				Name:             "file_id",
				ModalDisplayName: "File to Upload",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_FILE,
				Description:      "File registered in Mythic to write to the device",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, GroupName: "Default", UIModalPosition: 1},
				},
			},
			{
				Name:             "remote_path",
				ModalDisplayName: "Remote Path",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_STRING,
				Description:      "Where to write the file, e.g. /data/local/tmp/tool",
				DefaultValue:     "",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, GroupName: "Default", UIModalPosition: 2},
				},
			},
			{
				Name:             "overwrite",
				ModalDisplayName: "Overwrite",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_BOOLEAN,
				Description:      "Overwrite the destination if it already exists",
				DefaultValue:     false,
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: false, GroupName: "Default", UIModalPosition: 3},
				},
			},
		},
		TaskFunctionCreateTasking: func(taskData *agentstructs.PTTaskMessageAllData) agentstructs.PTTaskCreateTaskingMessageResponse {
			response := passArgsToAgent(taskData)
			remotePath, _ := taskData.Args.GetStringArg("remote_path")
			displayParams := fmt.Sprintf("-> %s", remotePath)
			response.DisplayParams = &displayParams
			return response
		},
		TaskFunctionParseArgDictionary: func(args *agentstructs.PTTaskMessageArgsData, input map[string]interface{}) error {
			if err := args.LoadArgsFromDictionary(input); err != nil {
				return err
			}
			// the file browser only gives us a path, so register nothing and let the agent fail loudly
			if _, err := args.GetStringArg("file_id"); err != nil {
				args.SetArgValue("file_id", "")
			}
			return nil
		},
		TaskFunctionParseArgString: func(args *agentstructs.PTTaskMessageArgsData, input string) error {
			if input == "" {
				return nil
			}
			return args.LoadArgsFromJSONString(input)
		},
	})
}

