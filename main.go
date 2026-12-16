package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/mfcktol/tjanitor-cli/internal/janitor"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "tjanitor:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("tjanitor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	ttl := fs.Duration("ttl", 24*time.Hour, "minimum age of directories to remove")
	dryRun := fs.Bool("dry-run", false, "report candidates without deleting them")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: tjanitor <root> --ttl 24h [--dry-run]")
	}
	if *ttl <= 0 {
		return fmt.Errorf("ttl must be positive")
	}

	root := fs.Arg(0)
	candidates, err := janitor.Scan(root, *ttl, time.Now())
	if err != nil {
		return err
	}
	removed, err := janitor.Execute(candidates, *dryRun)
	if err != nil {
		return err
	}

	action := "removed"
	if *dryRun {
		action = "would remove"
	}
	for _, candidate := range removed {
		fmt.Fprintf(stdout, "%s\t%s\t%s\n", action, candidate.ModTime.Format(time.RFC3339), candidate.Path)
	}
	fmt.Fprintf(stdout, "%s %d %s\n", action, len(removed), pluralDirectory(len(removed)))
	return nil
}

func pluralDirectory(n int) string {
	if n == 1 {
		return "directory"
	}
	return "directories"
}
