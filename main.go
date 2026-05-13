package main

import (
	"github.com/lxn/walk"
)

func main() {
	if !acquireSingleInstance() {
		walk.MsgBox(
			nil,
			"BoraPede",
			"O Assistente de Impressão BoraPede já está em execução.",
			walk.MsgBoxIconInformation,
		)
		return
	}

	setupLog()
	runApp()
}
