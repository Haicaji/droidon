//go:build (linux || darwin) && (pwd || debug)

package pwd

import (
	// Standard

	"os"

	// Poseidon

	"github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pkg/tasks/taskRegistrar"
	"github.com/MythicAgents/droidon/Payload_Type/droidon/droidon/agent_code/pkg/utils/structs"
)

func init() {
	taskRegistrar.Register("pwd", Run)
}

// Run - interface method that retrieves a process list
func Run(task structs.Task) {
	msg := task.NewResponse()
	dir, err := os.Getwd()
	if err != nil {
		msg.SetError(err.Error())
		task.Job.SendResponses <- msg
		return
	}
	msg.Completed = true
	msg.UserOutput = dir
	task.Job.SendResponses <- msg
	return
}
