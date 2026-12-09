package main

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/jarrodb/ritesh/server/tool"
)

// renderText shows a result to a person as mdm's terminal does: a list of
// records as columns, a record as key and value lines, names first and ids
// last. --json prints the API's JSON instead.
func renderText(w io.Writer, out any, _ tool.Render) error {
	switch v := out.(type) {
	case nil:
		return nil
	case string:
		_, err := io.WriteString(w, strings.TrimRight(v, "\n")+"\n")
		return err
	case []any:
		if rows, ok := records(v); ok {
			return table(w, rows)
		}
	case map[string]any:
		return record(w, v)
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

func records(list []any) ([]map[string]any, bool) {
	rows := make([]map[string]any, 0, len(list))
	for _, x := range list {
		m, ok := x.(map[string]any)
		if !ok {
			return nil, false
		}
		rows = append(rows, m)
	}
	return rows, true
}

// rank orders columns: names and labels first, ids last.
func rank(k string) int {
	switch {
	case k == "name" || k == "display_name" || k == "email" || k == "title":
		return 0
	case k == "id" || strings.HasSuffix(k, "_id"):
		return 3
	case strings.HasSuffix(k, "_at"):
		return 2
	}
	return 1
}

func orderKeys(keys []string) []string {
	slices.SortStableFunc(keys, func(a, b string) int {
		if d := rank(a) - rank(b); d != 0 {
			return d
		}
		return strings.Compare(a, b)
	})
	return keys
}

// scalar shows a value in one cell; nested values are left to --json.
func scalar(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "", true
	case string:
		return x, true
	case bool, json.Number, float64, int64:
		return fmt.Sprint(x), true
	}
	return "", false
}

func table(w io.Writer, rows []map[string]any) error {
	if len(rows) == 0 {
		_, err := io.WriteString(w, "(none)\n")
		return err
	}
	seen := map[string]bool{}
	var cols []string
	for _, r := range rows {
		for k, v := range r {
			if _, ok := scalar(v); ok && !seen[k] {
				seen[k] = true
				cols = append(cols, k)
			}
		}
	}
	cols = orderKeys(cols)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, strings.ToUpper(strings.Join(cols, "\t")))
	for _, r := range rows {
		cells := make([]string, len(cols))
		for i, c := range cols {
			cells[i], _ = scalar(r[c])
		}
		_, _ = fmt.Fprintln(tw, strings.Join(cells, "\t"))
	}
	return tw.Flush()
}

func record(w io.Writer, m map[string]any) error {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	keys = orderKeys(keys)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, k := range keys {
		s, ok := scalar(m[k])
		if !ok {
			b, err := json.Marshal(m[k])
			if err != nil {
				return err
			}
			s = string(b)
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\n", k, s)
	}
	return tw.Flush()
}
