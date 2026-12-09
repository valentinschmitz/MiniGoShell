package commands

import (
	"MiniGoShell/lib"
	"os"
)

func Quit_Command() {
	lib.Print().Success("Bye ! Bye !")
	os.Exit(0)
}
