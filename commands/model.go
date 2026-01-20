package commands

import (
	"log"
	"os"

	"github.com/beyond3800/hawk/lib"
	"github.com/spf13/cobra"
)

var makeModelCmd = &cobra.Command{
	Use:   "model [name]",
	Short: "Create a new model",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		name := args[0]

		dir := "models"
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatal(err)
		}
		if err := lib.GenerateTemplate(name,"model"); err != nil{
			log.Println(err)
			return
		}

		log.Println("✅ Model created:")
	},
}
func init(){
	rootCmd.AddCommand(makeModelCmd)
}
