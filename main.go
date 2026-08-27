package main

import (
	"flag"
	"fmt"
	"os"

	"gjk-epa/internal/api"
	"gjk-epa/internal/cli"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "serve" {
		if err := runServe(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "gjk-epa:", err)
			os.Exit(1)
		}
		return
	}
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	srv := api.New(api.Config{Addr: *addr})
	fmt.Fprintf(os.Stderr, "gjk-epa: listening on %s\n", *addr)
	return srv.ListenAndServe()
}
