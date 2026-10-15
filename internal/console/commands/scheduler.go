package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var schedulerCmd  = &cobra.Command{
	Use: "scheduler",
	Short: "Configure the scheduler, creates the neccesary folder/file",
	Run: func(cmd *cobra.Command, args []string){
		dir := "bootstrap/schedulers"
		_,err := os.Stat(dir)
		if err !=nil{
			if os.IsNotExist(err) {
				if err := os.MkdirAll(dir, 0755); err != nil {
					fmt.Println("Unable to create schedulers directory:", err)
					return
				}
			}
		}
	},
}


func SchedulerCommand() *cobra.Command {
	return schedulerCmd
}