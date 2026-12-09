package commands

import (
	"MiniGoShell/lib"
)

func Get_Exit_Code(last_exit_code *int) {
	if *last_exit_code == 0 {
		lib.Print().Success("0")
	} else {
		lib.Print().Error("%d", *last_exit_code)
	}
}
