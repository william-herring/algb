package main

type FindCmd struct {
	StartState string `arg:"" name:"start" help:"The state string or scramble representing the cube state to begin searching from."`
	EndState   string `arg:"" name:"end" help:"The state string or scramble representing the cube state to end searching at."`
	Count      int    `arg:"" optional:"" name:"count" help:"The maximum number of algorithm results to return."`
	UseLayers  []byte `arg:"" optional:"" name:"use-layers" help:"The layer axes on which turns are permitted to find algorithms."`
}

func (cmd *FindCmd) Run() error {
	return nil
}
