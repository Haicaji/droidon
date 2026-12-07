package agentfunctions

import (
	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
	"github.com/MythicMeta/MythicContainer/logging"
	"github.com/mitchellh/mapstructure"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "download",
		Description:         "Download a file from the device.",
		HelpString:          "download [path]",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1020", "T1030", "T1041"},
		SupportedUIFeatures: []string{"file_browser:download"},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: true,
		},
		TaskFunctionCreateTasking: func(taskData *agentstructs.PTTaskMessageAllData) agentstructs.PTTaskCreateTaskingMessageResponse {
			response := passArgsToAgent(taskData)
			if displayParams, err := taskData.Args.GetFinalArgs(); err != nil {
				logging.LogError(err, "Failed to get final arguments for task")
				response.Success = false
				response.Error = err.Error()
				return response
			} else {
				response.DisplayParams = &displayParams
			}
			return response
		},
		// clicking "download" in the file browser hands us a dictionary; the agent just wants the path
		TaskFunctionParseArgDictionary: func(args *agentstructs.PTTaskMessageArgsData, input map[string]interface{}) error {
			fileBrowserData := agentstructs.FileBrowserTask{}
			if err := mapstructure.Decode(input, &fileBrowserData); err != nil {
				logging.LogError(err, "Failed to parse file browser data")
				return err
			}
			args.SetManualArgs(fileBrowserData.FullPath)
			return nil
		},
		TaskFunctionParseArgString: noopParseArgs,
	})
}
