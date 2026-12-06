package main

import (
	"os"

	"github.com/aj130142/Dicc_yourProyect/internal/cli"
)

// version se inyecta en releases con -X main.version=<tag>.
var version = "dev"

func main() {
	cli.Version = version
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
