package main

import (
	"flag"
	"sic/client"
)

var (
	FlagServer   *string = flag.String("s", "", "server endpoint")
	FlagDevice   *string = flag.String("d", "", "device name")
	FlagVerbose  *bool   = flag.Bool("v", false, "verbose mode (default false)")
)

func main() {
	flag.Parse()
	client.Serve(*FlagServer, *FlagDevice, *FlagVerbose)
}
