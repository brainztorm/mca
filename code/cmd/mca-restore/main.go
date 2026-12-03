// Commande mca-restore : portage Go de `forgejo_restore.py` (MCA-389, lot 3). Mêmes actions, mêmes options, mêmes sorties.
//
//	mca-restore inspecter --zip Z
//	mca-restore preparer  --zip Z [--data /data] [--repos /data/git/gitea-repositories]
//	mca-restore annuler   [--data /data]
//	mca-restore finaliser [--data /data]
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/brainztorm/mca/code/internal/restore"
	"github.com/brainztorm/mca/code/internal/store"
)

var actions = []string{"inspecter", "preparer", "annuler", "finaliser"}

type options struct {
	action, zip, data, repos string
}

type cancelResult struct {
	Annule bool `json:"annule"`
}

type finalizeResult struct {
	Finalise bool `json:"finalise"`
}

var prog = filepath.Base(os.Args[0])

func usage() string {
	head := "usage: " + prog + " [-h] [--zip ZIP] [--data DATA] [--repos REPOS]"
	pos := "{" + strings.Join(actions, ",") + "}"
	if len(head)+1+len(pos) <= 78 {
		return head + " " + pos + "\n"
	}
	return head + "\n" + strings.Repeat(" ", len("usage: "+prog+" ")) + pos + "\n"
}

func help() string {
	return usage() + "\nRestauration de Forgejo par remplacement complet (décision MCA-161 = A), exécutée dans un pod d'aide qui monte le\n" +
		"volume de Forgejo\n\npositional arguments:\n  {" + strings.Join(actions, ",") + "}\n\noptions:\n" +
		"  -h, --help            show this help message and exit\n  --zip ZIP\n  --data DATA\n  --repos REPOS\n"
}

func argError(msg string) {
	_, _ = fmt.Fprint(os.Stderr, usage())
	_, _ = fmt.Fprintf(os.Stderr, "%s: error: %s\n", prog, msg)
	os.Exit(2)
}

func looksNegativeNumber(s string) bool {
	if !strings.HasPrefix(s, "-") || len(s) < 2 {
		return false
	}
	for _, c := range s[1:] {
		if (c < '0' || c > '9') && c != '.' {
			return false
		}
	}
	return true
}

// parse reproduit le comportement d'argparse pour ce programme : abréviations uniques d'options, forme --opt=valeur, positionnel libre.
func parse(args []string) options {
	o := options{data: "/data", repos: "/data/git/gitea-repositories"}
	longs := []string{"--help", "--zip", "--data", "--repos"}
	var positional, extra []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			positional = append(positional, args[i+1:]...)
			i = len(args)
		case a == "-h":
			fmt.Print(help())
			os.Exit(0)
		case strings.HasPrefix(a, "--"):
			name, val, hasVal := strings.Cut(a, "=")
			var match []string
			for _, l := range longs {
				if l == name {
					match = []string{l}
					break
				}
				if strings.HasPrefix(l, name) {
					match = append(match, l)
				}
			}
			if len(match) == 0 {
				extra = append(extra, a)
				continue
			}
			if len(match) > 1 {
				argError(fmt.Sprintf("ambiguous option: %s could match %s", name, strings.Join(match, ", ")))
			}
			if match[0] == "--help" {
				fmt.Print(help())
				os.Exit(0)
			}
			if !hasVal {
				if i+1 >= len(args) || (strings.HasPrefix(args[i+1], "-") && args[i+1] != "-" && !looksNegativeNumber(args[i+1])) {
					argError(fmt.Sprintf("argument %s: expected one argument", match[0]))
				}
				i++
				val = args[i]
			}
			switch match[0] {
			case "--zip":
				o.zip = val
			case "--data":
				o.data = val
			case "--repos":
				o.repos = val
			}
		case strings.HasPrefix(a, "-") && a != "-" && !looksNegativeNumber(a):
			extra = append(extra, a)
		default:
			positional = append(positional, a)
		}
	}
	if len(positional) > 0 {
		o.action = positional[0]
		valid := false
		for _, a := range actions {
			valid = valid || a == o.action
		}
		if !valid {
			quoted := make([]string, len(actions))
			for i, a := range actions {
				quoted[i] = "'" + a + "'"
			}
			argError(fmt.Sprintf("argument action: invalid choice: '%s' (choose from %s)", o.action, strings.Join(quoted, ", ")))
		}
		extra = append(extra, positional[1:]...)
	} else {
		argError("the following arguments are required: action")
	}
	if len(extra) > 0 {
		argError("unrecognized arguments: " + strings.Join(extra, " "))
	}
	return o
}

func writeJSON(v any) error {
	b, err := store.MarshalPythonDefaultJSON(v)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(b, '\n'))
	return err
}

func main() {
	o := parse(os.Args[1:])
	if err := run(o); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ÉCHEC : %v\n", err)
		os.Exit(1)
	}
}

func run(o options) error {
	if (o.action == "inspecter" || o.action == "preparer") && o.zip == "" {
		return fmt.Errorf("--zip est obligatoire")
	}
	switch o.action {
	case "inspecter":
		meta, err := restore.Inspect(o.zip)
		if err != nil {
			return err
		}
		return writeJSON(meta)
	case "preparer":
		summary, err := restore.Prepare(o.zip, o.data, o.repos)
		if err != nil {
			return err
		}
		return writeJSON(summary)
	case "annuler":
		if err := restore.Cancel(o.data); err != nil {
			return err
		}
		return writeJSON(cancelResult{Annule: true})
	case "finaliser":
		restore.Finalize(o.data)
		return writeJSON(finalizeResult{Finalise: true})
	}
	return nil
}
