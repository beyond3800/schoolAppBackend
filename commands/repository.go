package commands

import (
	"fmt"
	"log"
	"os"

	"github.com/beyond3800/hawk/lib"
	"github.com/spf13/cobra"
)

var repository = &cobra.Command{
	Use: "repository",
	Short: "Use to create repository file",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dir :="repositories"
		_,err := os.Stat(dir)
		if err !=nil{
			if err := os.Mkdir(dir, 0755); err != nil{
				fmt.Println("Unable to create file")
			}
		}
		err = lib.GenerateTemplate(args[0],"repository")
		if err != nil{
			fmt.Println("Unable to create file")
			return
		}
		log.Printf(`Repository created successfully`)
	},
}

func init(){
	make.AddCommand(repository)
}