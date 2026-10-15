package queue

import (
	"github.com/beyond3800/hawk/internal/bootstrap"
	"github.com/spf13/cobra"
)

var queueWorkCmd  = &cobra.Command{
	Use: "work",
	Short: "Queue work runs the jobs and queues",
	Run: func(cmd *cobra.Command, args []string) {
		bootstrap.RunApp("hawk_queue_work")
	},
}


func WorkCommand() *cobra.Command {
	return queueWorkCmd
}
