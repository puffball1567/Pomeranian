package sourcepackagecli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/puffball1567/pomeranian/internal/sourcepackages"
)

func reportOutdated(ctx context.Context, project string, names []string, all, asJSON bool, out io.Writer) error {
	rows, err := sourcepackages.Outdated(ctx, project, names, all)
	if err != nil {
		return err
	}
	if asJSON {
		return json.NewEncoder(out).Encode(rows)
	}
	if len(rows) == 0 {
		_, err = fmt.Fprintln(out, "No outdated source packages")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	if _, err = fmt.Fprintln(w, "PACKAGE\tCURRENT\tWANTED\tLATEST\tREQUIREMENT\tACTION"); err != nil {
		return err
	}
	for _, row := range rows {
		if row.Wanted == "" {
			row.Wanted = "-"
		}
		if row.Latest == "" {
			row.Latest = "-"
		}
		if _, err = fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%q\t%s\n", row.Name, row.Current, row.Wanted, row.Latest, row.Requirement, row.Action); err != nil {
			return err
		}
	}
	return w.Flush()
}
