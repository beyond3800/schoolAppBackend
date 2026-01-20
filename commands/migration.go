package commands

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var migrationCmd = &cobra.Command{
	Use: "make:migration [name]",
	Short: "Make migration table",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		timestamp := time.Now().Format("20060102150405")
		up := fmt.Sprintf("%s_%s.up.sql",timestamp,name)
		down := fmt.Sprintf("%s_%s.down.sql",timestamp,name)
		migrationDir := "migrations"

		if err := os.MkdirAll(migrationDir,0755); err != nil{
			log.Fatal(err)
		}
		upPath := filepath.Join(migrationDir,up)
		downPath := filepath.Join(migrationDir,down)
		content := fmt.Sprintf(`
		CREATE TABLE %s (
			id CHAR(36) PRIMARY KEY,
			name VARCHAR(100)
		);`,name)
		os.WriteFile(upPath,[]byte(content),0644)
		os.WriteFile(downPath,[]byte(content),0644)

		log.Println("📄 Migration created:")
		log.Println("  ", upPath)
		log.Println("  ", downPath)
	},
}


func init() {
	rootCmd.AddCommand(migrationCmd)
}


