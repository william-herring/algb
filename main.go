package main

import (
	"github.com/alecthomas/kong"
)

var CLI struct {
	Find FindCmd `cmd:"find" help:"Find algorithms to transition between two designated cube states."`
}

func main() {
	ctx := kong.Parse(&CLI)
	err := ctx.Run(&CLI)
	ctx.FatalIfErrorf(err)
}
