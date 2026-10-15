package queue

import (
	"github.com/beyond3800/hawk/internal/bootstrap"
	
	"github.com/spf13/cobra"
)

var queuesCmd  = &cobra.Command{
	Use: "check",
	Short: "Shows all the registered queues",
	Run: func(cmd *cobra.Command, args []string) {
		bootstrap.RunApp("hawk_queues")
	},
}


func QueuesCommand() *cobra.Command {
	return queuesCmd
}