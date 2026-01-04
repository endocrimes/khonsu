// package main is the primary entrypoint for the monlithic khonsu binary
package main

import (
	"io"
	"log"

	"github.com/alecthomas/kong"
)

type rootCmd struct {
	Server serverCmd `cmd:"" help:"Run the server"`
}

func main() {
	cli := rootCmd{}
	logger := log.New(io.Discard, "", log.LstdFlags)
	kctx := kong.Parse(&cli,
		kong.Name("khonsu"),
		kong.Description("A terrible little orchestrator"),
		kong.UsageOnError(),
		kong.Bind(logger))
	err := kctx.Run()
	kctx.FatalIfErrorf(err)
}
