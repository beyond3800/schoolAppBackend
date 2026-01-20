package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "go-CLI",
	Short: "A Laravel-style CLI tool in Go",
	Long:  "Custom CLI built with Cobra for scaffolding, serving, and migrations.",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute () {
	if rootCmd.Execute() != nil{
		fmt.Println("invalid command")
		os.Exit(1)
	}
}