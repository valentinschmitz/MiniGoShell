package commands

import (
	"os"

	"github.com/fatih/color"
)

func Quit_Command() {
	color.Green("Bye ! Bye !")
	os.Exit(0)
}
