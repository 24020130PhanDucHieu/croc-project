// Command report merges the CSV parts of an automatic-technique evaluation
// (later parts replace earlier ones for the same file and rate) and prints the
// markdown tables.
//
//	go run ./bench/autoeval/report bench/results/autoeval1 bench/results/autoeval2
package main

import (
	"fmt"
	"os"

	"croc-desktop/bench/autoeval"
)

func load(prefix string) ([]autoeval.Run, []autoeval.Choice, error) {
	rf, err := os.Open(prefix + "-runs.csv")
	if err != nil {
		return nil, nil, err
	}
	defer rf.Close()
	runs, err := autoeval.ReadRuns(rf)
	if err != nil {
		return nil, nil, fmt.Errorf("%s-runs.csv: %w", prefix, err)
	}
	cf, err := os.Open(prefix + "-choices.csv")
	if err != nil {
		return nil, nil, err
	}
	defer cf.Close()
	choices, err := autoeval.ReadChoices(cf)
	if err != nil {
		return nil, nil, fmt.Errorf("%s-choices.csv: %w", prefix, err)
	}
	return runs, choices, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: report <prefix> [<prefix>...]  (reads <prefix>-runs.csv and <prefix>-choices.csv)")
		os.Exit(2)
	}
	var runs []autoeval.Run
	var choices []autoeval.Choice
	for _, p := range os.Args[1:] {
		r, c, err := load(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		runs, choices = autoeval.Merge(runs, choices, r, c)
	}
	fmt.Print(autoeval.Markdown(autoeval.Summarize(runs, choices)))
}
