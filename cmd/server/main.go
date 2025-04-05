package main

import (
	"flag"
	"os"
	"sic/server"
)

var (
	FlagConfig   *string = flag.String("c", "config.yaml", "configuration file")
	FlagVerbose  *bool   = flag.Bool("v", false, "verbose mode (default false)")
	FlagHash *string = flag.String("h", "", "input hash csv file")
)

func main() {
	flag.Parse()
	if *FlagHash != "" {
		server.InsertHash(*FlagConfig, *FlagHash, *FlagVerbose)
		os.Exit(0)
	}
	server.Serve(*FlagConfig, *FlagVerbose)
}
