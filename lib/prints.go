package lib

import (
	"fmt"
	"os"
	"os/user"

	"github.com/fatih/color"
)

type Print_Struct struct{}

func Print() *Print_Struct {
	return &Print_Struct{}
}

func (p *Print_Struct) Success(format string, args ...any) {
	color.Green(format, args...)
}

func (p *Print_Struct) Warning(format string, args ...any) {
	color.Yellow(format, args...)
}

func (p *Print_Struct) Error(format string, args ...any) {
	color.Red(format, args...)
}

func (p *Print_Struct) Prefix() {
	current_user, err := user.Current()

	if err != nil {
		Print().Error("Error: %v", err)
		os.Exit(84)
	}

	color := color.New(color.FgCyan, color.Bold)
	color.Printf("%s$%s> ", current_user.Username, current_user.HomeDir)
}

func (p *Print_Struct) Version() {
	version, err := os.ReadFile("version")

	fmt.Print("\033[H\033[2J")
	if err != nil {
		Print().Warning("No version was found !")
	}
	Print().Success(string(version))
}
