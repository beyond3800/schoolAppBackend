package commands

import (
	"fmt"
	"os"

	"github.com/beyond3800/hawk/lib"
	"github.com/spf13/cobra"
)
var isApi bool
var controller = &cobra.Command{
	Use: "controller",
	Short: "creates a controller in the controller's folder",
	Run: func(cmd *cobra.Command, args []string) {
		_,err:= os.Stat("controllers");
		if  os.IsNotExist(err) {
			err := os.Mkdir("controllers",0755)
			if err !=nil {
				fmt.Println("Unable to create contoller folder")
			}
		}
		// var content string
		// if isApi{
			// fmt.Println("you are creating an api controller")
			// string(s[0])
			name:=args[0]
			// capitalizeName := strings.ToUpper(string(name[0]))+string(name[1:])
			err =lib.GenerateTemplate(name,"controller")
			if err != nil{
				fmt.Println(err)
				return
			}
		// }
		// else{
			// txt,err:= os.ReadFile("./files/api.txt")
			// if err != nil{
			// 	fmt.Println("unable to read")
			// }
			// content = string(txt)
		// }
		// err = os.WriteFile("./controllers/"+args[0]+".go",[]byte(content),0644)
		// if err != nil {
		// 	fmt.Println("Unable to create controller")
		// }
		// fmt.Print("creating a controller........\n controller created successfully")
	},
}
func init()  {
	make.AddCommand(controller)
	// controller.Flags().BoolVarP(&isApi,"api","a",false,"Generating Api controller")
}