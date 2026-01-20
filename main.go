package main

import (
	"github.com/beyond3800/hawk/commands"
	"github.com/beyond3800/hawk/db"
)

func main() {
	db.Connect()
	commands.Execute()
}
