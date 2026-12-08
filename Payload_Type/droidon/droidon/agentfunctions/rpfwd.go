package agentfunctions

import (
	"fmt"

	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
	"github.com/MythicMeta/MythicContainer/logging"
	"github.com/MythicMeta/MythicContainer/mythicrpc"
	"github.com/MythicMeta/MythicContainer/rabbitmq"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "rpfwd",
		Description:         "Start or stop a reverse port forward: the agent listens on the device, and every connection is relayed through the C2 channel to a host Mythic can reach.",
		HelpString:          "rpfwd",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1090"},
		CommandParameters: []agentstructs.CommandParameter{
			{
				Name:             "action",
				ModalDisplayName: "Action",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_CHOOSE_ONE,
				Choices:          []string{"start", "stop"},
				DefaultValue:     "start",
				Description:      "Start or stop the reverse port forward",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 1, GroupName: "start"},
					{ParameterIsRequired: true, UIModalPosition: 1, GroupName: "stop"},
				},
			},
			{
				Name:             "port",
				ModalDisplayName: "Local Port",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_NUMBER,
				DefaultValue:     7000,
				Description:      "Port the agent listens on, on the device",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 2, GroupName: "start"},
					{ParameterIsRequired: true, UIModalPosition: 2, GroupName: "stop"},
				},
			},
			{
				Name:             "remote_ip",
				ModalDisplayName: "Remote IP",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_STRING,
				DefaultValue:     "127.0.0.1",
				Description:      "Where Mythic dials to for each connection (must be reachable from the Mythic server)",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 3, GroupName: "start"},
				},
			},
			{
				Name:             "remote_port",
				ModalDisplayName: "Remote Port",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_NUMBER,
				DefaultValue:     7000,
				Description:      "Port Mythic dials on remote_ip for each connection",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 4, GroupName: "start"},
				},
			},
		},
		TaskFunctionCreateTasking: func(taskData *agentstructs.PTTaskMessageAllData) agentstructs.PTTaskCreateTaskingMessageResponse {
			response := agentstructs.PTTaskCreateTaskingMessageResponse{
				Success: true,
				TaskID:  taskData.Task.ID,
			}
			action, err := taskData.Args.GetStringArg("action")
			if err != nil {
				response.Success = false
				response.Error = err.Error()
				return response
			}
			port, err := taskData.Args.GetNumberArg("port")
			if err != nil {
				response.Success = false
				response.Error = err.Error()
				return response
			}
			if action == "start" {
				remotePort, err := taskData.Args.GetNumberArg("remote_port")
				if err != nil {
					response.Success = false
					response.Error = err.Error()
					return response
				}
				remoteIP, err := taskData.Args.GetStringArg("remote_ip")
				if err != nil {
					response.Success = false
					response.Error = err.Error()
					return response
				}
				displayString := fmt.Sprintf("start on device port %.0f -> %s:%.0f", port, remoteIP, remotePort)
				response.DisplayParams = &displayString
				proxyResponse, err := mythicrpc.SendMythicRPCProxyStart(mythicrpc.MythicRPCProxyStartMessage{
					PortType:   rabbitmq.CALLBACK_PORT_TYPE_RPORTFWD,
					LocalPort:  int(port),
					RemotePort: int(remotePort),
					RemoteIP:   remoteIP,
					TaskID:     taskData.Task.ID,
				})
				if err != nil {
					logging.LogError(err, "Failed to start rpfwd proxy")
					response.Success = false
					response.Error = err.Error()
					return response
				}
				if !proxyResponse.Success {
					response.Success = false
					response.Error = proxyResponse.Error
					return response
				}
				// the agent only needs the port; the remote target lives on the Mythic side
				taskData.Args.RemoveArg("remote_port")
				taskData.Args.RemoveArg("remote_ip")
				taskData.Args.SetManualParameterGroup("start")
				return response
			}

			displayString := fmt.Sprintf("stop on device port %.0f", port)
			response.DisplayParams = &displayString
			proxyResponse, err := mythicrpc.SendMythicRPCProxyStop(mythicrpc.MythicRPCProxyStopMessage{
				PortType: rabbitmq.CALLBACK_PORT_TYPE_RPORTFWD,
				Port:     int(port),
				TaskID:   taskData.Task.ID,
			})
			if err != nil {
				logging.LogError(err, "Failed to stop rpfwd proxy")
				response.Success = false
				response.Error = err.Error()
				return response
			}
			if !proxyResponse.Success {
				response.Success = false
				response.Error = proxyResponse.Error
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
