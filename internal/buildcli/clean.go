package buildcli

import (
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/projectcache"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"io"
)

func Clean(args []string, log io.Writer) error {
	f := flag.NewFlagSet("pomec clean", flag.ContinueOnError)
	f.SetOutput(log)
	path := f.String("project", "pomec.json", "select project")
	cache := f.Bool("cache", false, "clear only cached objects and their Koichiro results")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("clean accepts no filenames")
	}
	c, err := projectconfig.Read(*path)
	if err != nil {
		return err
	}
	store, err := projectcache.Open(c.Path)
	if err != nil {
		return err
	}
	count, err := store.Clean(c.Path, *cache)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(log, "Cleaned %d project entries\n", count)
	return err
}
