package scheduler

import (
	"github.com/beyond3800/hawk/internal/bootstrap"
	"github.com/spf13/cobra"
)



var allScheduleCmd  = &cobra.Command{
	Use: "check",
	Short: "Runs the ready scheduler",
	RunE: func(cmd *cobra.Command, args []string) error{
		return bootstrap.RunApp("hawk_scheduler_all")
	},
}


func AllScheduleCommand() *cobra.Command {
	return allScheduleCmd
}