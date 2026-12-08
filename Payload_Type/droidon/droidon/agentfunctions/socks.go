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
		Name:                "socks",
		Description:         "Start or stop a SOCKS5 proxy. Mythic listens; every connection is relayed to the device, which dials the destination.",
		HelpString:          "socks",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1572"},
		CommandParameters: []agentstructs.CommandParameter{
			{
				Name:             "action",
				ModalDisplayName: "Action",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_CHOOSE_ONE,
				Choices:          []string{"start", "stop", "flush"},
				DefaultValue:     "start",
				Description:      "Start, stop, or reset every open socks connection",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 1},
				},
			},
			{
				Name:             "port",
				ModalDisplayName: "SOCKS5 Port",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_NUMBER,
				DefaultValue:     7005,
				Description:      "Port Mythic listens on for SOCKS5 (on the Mythic server)",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 2},
				},
			},
			{
				Name:             "username",
				ModalDisplayName: "Username",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_STRING,
				DefaultValue:     "",
				Description:      "Optional username to require on the SOCKS5 port",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: false, UIModalPosition: 3},
				},
			},
			{
				Name:             "password",
				ModalDisplayName: "Password",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_STRING,
				DefaultValue:     "",
				Description:      "Optional password to require on the SOCKS5 port",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: false, UIModalPosition: 4},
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
			username, _ := taskData.Args.GetStringArg("username")
			password, _ := taskData.Args.GetStringArg("password")
			displayString := fmt.Sprintf("%s on port %.0f", action, port)
			response.DisplayParams = &displayString

			switch action {
			case "start":
				proxyResponse, err := mythicrpc.SendMythicRPCProxyStart(mythicrpc.MythicRPCProxyStartMessage{
					PortType:  rabbitmq.CALLBACK_PORT_TYPE_SOCKS,
					LocalPort: int(port),
					TaskID:    taskData.Task.ID,
					Username:  username,
					Password:  password,
				})
				if err != nil {
					logging.LogError(err, "Failed to start socks")
					response.Success = false
					response.Error = err.Error()
					return response
				}
				if !proxyResponse.Success {
					response.Success = false
					response.Error = proxyResponse.Error
				}
				return response
			case "stop":
				proxyResponse, err := mythicrpc.SendMythicRPCProxyStop(mythicrpc.MythicRPCProxyStopMessage{
					PortType: rabbitmq.CALLBACK_PORT_TYPE_SOCKS,
					Port:     int(port),
					TaskID:   taskData.Task.ID,
					Username: username,
					Password: password,
				})
				if err != nil {
					logging.LogError(err, "Failed to stop socks")
					response.Success = false
					response.Error = err.Error()
					return response
				}
				if !proxyResponse.Success {
					response.Success = false
					response.Error = proxyResponse.Error
				}
				return response
			default: // flush
				response.DisplayParams = &displayString
				return response
			}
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
