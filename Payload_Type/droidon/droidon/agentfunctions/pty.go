package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
	"github.com/MythicMeta/MythicContainer/logging"
	"github.com/MythicMeta/MythicContainer/mythicrpc"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "pty",
		Description:         "Open an interactive shell over a pty. Gives you job control, ctrl-c, and prompts that need a tty (su, top).",
		HelpString:          "pty",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1059"},
		SupportedUIFeatures: []string{agentstructs.SUPPORTED_UI_FEATURE_TASK_RESPONSE_INTERACTIVE},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: true,
		},
		CommandParameters: []agentstructs.CommandParameter{
			{
				Name:             "program_path",
				CLIName:          "program_path",
				ModalDisplayName: "Program Path",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_STRING,
				Description:      "Program to run behind the pty",
				DefaultValue:     "/system/bin/sh",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: false},
				},
			},
		},
		TaskFunctionCreateTasking: func(taskData *agentstructs.PTTaskMessageAllData) agentstructs.PTTaskCreateTaskingMessageResponse {
			response := passArgsToAgent(taskData)
			programPath, err := taskData.Args.GetStringArg("program_path")
			if err != nil {
				response.Success = false
				response.Error = err.Error()
				return response
			}
			if programPath == "" {
				programPath = "/system/bin/sh"
			}
			response.DisplayParams = &programPath
			if _, err := mythicrpc.SendMythicRPCArtifactCreate(mythicrpc.MythicRPCArtifactCreateMessage{
				BaseArtifactType: "ProcessCreate",
				ArtifactMessage:  programPath,
				TaskID:           taskData.Task.ID,
			}); err != nil {
				logging.LogError(err, "Failed to send artifact")
			}
			return response
		},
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
