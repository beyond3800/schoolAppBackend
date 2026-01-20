package commands

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_"github.com/golang-migrate/migrate/v4/source/file"
)

var migrateCmd  = &cobra.Command{
	Use: "migrate",
	Short: "Migrate all table to database",
	Run: func(cmd *cobra.Command, args []string) {
		if err := godotenv.Load(); err != nil{
			log.Fatal("Error loading .env file")
		}
		dns := fmt.Sprintf(
			"mysql://%s:%s@tcp(%s:%s)/%s?parseTime=true",
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASS"),
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_NAME"),
		)
		
		m,err := migrate.New("file://migrations", dns)
		if err != nil {
			log.Fatal(err)
		}
		if err := m.Up(); err !=nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
		log.Println("Database migrated successfully")
		// migrate -path migrations -database "mysql://user:password@tcp(localhost:3306)/dbname" up
	},
}
func init(){
	rootCmd.AddCommand(migrateCmd)
}