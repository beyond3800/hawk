package scheduler

import (
	"github.com/beyond3800/hawk/internal/bootstrap"
	"github.com/spf13/cobra"
)



var runCmd  = &cobra.Command{
	Use: "run",
	Short: "Runs the ready scheduler",
	RunE: func(cmd *cobra.Command, args []string) error{
		return bootstrap.RunApp("hawk_scheduler_run")
	},
}


func RunCommand() *cobra.Command {
	return runCmd
}