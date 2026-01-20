package commands

import (
	"log"
	"os"

	// "path/filepath"
	// "strings"

	"github.com/beyond3800/hawk/lib"
	"github.com/spf13/cobra"
)

var service = &cobra.Command{
	Use: "service",
	Short: "Use to create service file",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dir := "services"
		if _,err := os.Stat(dir); err != nil{
			if err := os.MkdirAll(dir,0755); err != nil{
				log.Fatal("Unable to create folder")
			}
		}
		err := lib.GenerateTemplate(args[0],"service")
		if err != nil{
			log.Fatal(err)
			log.Fatal("Unable to create service")
			return
		}
		log.Println("Service created successfully")
	},
}

func init(){
	make.AddCommand(service)
}