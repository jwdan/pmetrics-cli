package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
)

type row struct {
	Path       string
	Words      int
	Lines      int
	Repetition float64
	TopToken   string
	TopCount   int
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	dir, top, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "pmetrics: %v\n", err)
		return 2
	}
	rows, err := collect(dir)
	if err != nil {
		fmt.Fprintf(stderr, "pmetrics: %v\n", err)
		return 1
	}
	if len(rows) == 0 {
		fmt.Fprintf(stderr, "pmetrics: no prompt files in %s\n", dir)
		return 1
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Repetition == rows[j].Repetition {
			return rows[i].Path < rows[j].Path
		}
		return rows[i].Repetition > rows[j].Repetition
	})
	if len(rows) > top {
		rows = rows[:top]
	}
	printReport(stdout, rows)
	return 0
}

func parseArgs(args []string) (string, int, error) {
	top := 10
	dir := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--top" || arg == "-top":
			if i+1 >= len(args) {
				return "", 0, errors.New("--top needs a value")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				return "", 0, errors.New("--top must be a positive integer")
			}
			top = n
		case strings.HasPrefix(arg, "--top=") || strings.HasPrefix(arg, "-top="):
			value := strings.SplitN(arg, "=", 2)[1]
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 {
				return "", 0, errors.New("--top must be a positive integer")
			}
			top = n
		case strings.HasPrefix(arg, "-"):
			return "", 0, fmt.Errorf("unknown flag %s", arg)
		default:
			if dir != "" {
				return "", 0, errors.New("expected exactly one prompts directory")
			}
			dir = arg
		}
	}
	if dir == "" {
		return "", 0, errors.New("missing prompts directory")
	}
	return dir, top, nil
}

func collect(dir string) ([]row, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var rows []row
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		m := Analyze(entry.Name(), data)
		rows = append(rows, row{
			Path:       m.Path,
			Words:      m.Words,
			Lines:      m.Lines,
			Repetition: m.Repetition,
			TopToken:   m.TopToken,
			TopCount:   m.TopCount,
		})
	}
	return rows, nil
}

func printReport(w io.Writer, rows []row) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PROMPT\tWORDS\tLINES\tREPEAT\tTOP_TOKEN")
	for _, r := range rows {
		top := "-"
		if r.TopToken != "" {
			top = fmt.Sprintf("%s(%d)", r.TopToken, r.TopCount)
		}
		fmt.Fprintf(tw, "%s\t%d\t%d\t%.1f%%\t%s\n", r.Path, r.Words, r.Lines, r.Repetition*100, top)
	}
	tw.Flush()
}
