package commands

import (
	"github.com/spf13/cobra"

	"github.com/beyond3800/hawk/internal/bootstrap"
)

var queueCmd  = &cobra.Command{
	Use: "queue",
	Short: "Queue is use to work on queues",
	RunE: func(cmd *cobra.Command, args []string) error{
		return bootstrap.RunApp("hawk_queue")
	},
}


func QueueCommand() *cobra.Command {
	return queueCmd
}