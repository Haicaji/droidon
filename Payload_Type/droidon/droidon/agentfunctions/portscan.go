package agentfunctions

import (
	"errors"

	agentstructs "github.com/MythicMeta/MythicContainer/agent_structs"
)

func init() {
	addCommand(agentstructs.Command{
		Name:                "portscan",
		Description:         "Scan hosts for open TCP ports, from the device's point of view.",
		HelpString:          "portscan",
		Version:             1,
		Author:              "Haicaji",
		MitreAttackMappings: []string{"T1046"},
		CommandParameters: []agentstructs.CommandParameter{
			{
				Name:             "hosts",
				ModalDisplayName: "Hosts to scan",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_ARRAY,
				DefaultValue:     []string{},
				Description:      "IPs, hostnames, or CIDR ranges",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 1},
				},
			},
			{
				Name:             "ports",
				ModalDisplayName: "Ports to scan",
				ParameterType:    agentstructs.COMMAND_PARAMETER_TYPE_ARRAY,
				DefaultValue:     []string{},
				Description:      "Ports or ranges, e.g. 22, 80, 8000-8100, or - for all",
				ParameterGroupInformation: []agentstructs.ParameterGroupInfo{
					{ParameterIsRequired: true, UIModalPosition: 2},
				},
			},
		},
		TaskFunctionCreateTasking: passArgsToAgent,
		TaskFunctionParseArgDictionary: func(args *agentstructs.PTTaskMessageArgsData, input map[string]interface{}) error {
			return args.LoadArgsFromDictionary(input)
		},
		TaskFunctionParseArgString: func(args *agentstructs.PTTaskMessageArgsData, input string) error {
			if input == "" {
				return errors.New("must supply arguments")
			}
			return args.LoadArgsFromJSONString(input)
		},
	})
}
