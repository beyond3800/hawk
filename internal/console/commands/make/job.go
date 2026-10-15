package Make

import (
	"fmt"
	"os"

	"github.com/beyond3800/hawk/internal/env"
	"github.com/beyond3800/hawk/internal/lib"
	templatecreator "github.com/beyond3800/hawk/internal/templateCreator"
	"github.com/beyond3800/hawk/util"
	"github.com/spf13/cobra"
)

var jobCmd = &cobra.Command{
	Use:   "job",
	Short: "Make job file",
	Long:  "This command is use to make job file in app/jobs folder\nUsage: make job [name]",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating job...")
		dir := "app/Jobs"
		name := args[0]

		_,err:= os.Stat(dir);
		if  os.IsNotExist(err) {
			err := os.Mkdir(dir,0755)
			if err !=nil {
				fmt.Println("Unable to create jobs folder")
			}
		}
		if lib.FileExist(dir,name){
			fmt.Println("This file already in" + dir)
			return
		}
		env.Load(".env")
		appName,_ := env.Get("APP_NAME")
		toSnake := util.ToSnake(name)
		data := templatecreator.Data{
			Name: name,
			AppName: appName,
			Data1: toSnake,
		}
		err = templatecreator.MakeTemplate(name+".go","job",dir, data)
		if err != nil{
			fmt.Println(err)
		}
		fmt.Println("Job created successfully")
	},
}

func JobCommand() *cobra.Command {
	return jobCmd
}
