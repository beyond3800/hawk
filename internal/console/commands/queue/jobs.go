package queue

import (
	"github.com/beyond3800/hawk/internal/bootstrap"
	
	"github.com/spf13/cobra"
)

var jobsCmd  = &cobra.Command{
	Use: "jobs",
	Short: "Shows all the registered jobs",
	Run: func(cmd *cobra.Command, args []string) {
		bootstrap.RunApp("hawk_jobs")
	},
}


func JobsCommand() *cobra.Command {
	return jobsCmd
}