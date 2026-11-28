package main

import (
	"github.com/alecthomas/kong"
)

var CLI struct {
	Find struct {
		StartState string `arg:"" name:"start" help:"The state string or scramble representing the cube state to begin searching from."`
		EndState   string `arg:"" name:"end" help:"The state string or scramble representing the cube state to end searching at."`
		Count      int    `arg:"" optional:"" name:"count" help:"The maximum number of algorithm results to return."`
		UseLayers  []byte `arg:"" optional:"" name:"use-layers" help:"The layer axes on which turns are permitted to find algorithms."`
	} `cmd:"find"`
}

func main() {
	ctx := kong.Parse(&CLI)
	switch ctx.Command() {
	case "find <start> <end>":
	default:
		panic(ctx.Command())
	}
}
