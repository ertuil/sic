package main

import (
	"flag"
	"sic/server"
)

var (
	FlagConfig   *string = flag.String("c", "config.yaml", "configuration file")
	FlagVerbose  *bool   = flag.Bool("v", false, "verbose mode (default false)")
)

func main() {
	flag.Parse()
	server.Serve(*FlagConfig, *FlagVerbose)
}
