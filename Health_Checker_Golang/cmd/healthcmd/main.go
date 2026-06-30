package main

import (
	"healtCli/internal/checker"
	"healtCli/internal/tui"
)

func main() {
	stream := checker.Start()
	app := tui.New(stream)
	app.Run()
}
