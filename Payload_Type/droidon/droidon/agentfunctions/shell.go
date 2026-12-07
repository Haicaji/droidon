package agentfunctions

import (
	"fmt"

	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
	"github.com/MythicMeta/MythicContainer/logging"
	"github.com/MythicMeta/MythicContainer/mythicrpc"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "shell",
		Description:         "Execute a command through /system/bin/sh (mksh on Android, not bash).",
		HelpString:          "shell [command]",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1059"},
		CommandAttributes: agentstructs.CommandAttribute{
			CommandIsSuggested: true,
		},
		TaskFunctionParseArgString:     noopParseArgs,
		TaskFunctionParseArgDictionary: noopParseDictArgs,
		TaskFunctionCreateTasking: func(taskData *agentstructs.PTTaskMessageAllData) agentstructs.PTTaskCreateTaskingMessageResponse {
			response := passArgsToAgent(taskData)
			command := taskData.Args.GetCommandLine()
			displayParams := fmt.Sprintf("/system/bin/sh -c %s", command)
			response.DisplayParams = &displayParams
			if _, err := mythicrpc.SendMythicRPCArtifactCreate(mythicrpc.MythicRPCArtifactCreateMessage{
				BaseArtifactType: "ProcessCreate",
				ArtifactMessage:  "/system/bin/sh -c " + command,
				TaskID:           taskData.Task.ID,
			}); err != nil {
				logging.LogError(err, "Failed to send artifact")
			}
			return response
		},
	})
}
