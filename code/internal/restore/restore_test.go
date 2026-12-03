package restore

import "testing"

func TestUnistrLikePython(t *testing.T) {
	cases := map[string]string{
		`r\00e9mi`: "rémi", `Émile`: "Émile", `a \+01F600 b`: "a 😀 b", `\U0001F680`: "🚀", `barre \\ fin`: `barre \ fin`,
		`inconnue \q et fin \`: `inconnue \q et fin \`, `\u000A`: "\n", `rien`: "rien",
	}
	for in, want := range cases {
		got, err := Unistr(in)
		if err != nil || got != want {
			t.Errorf("Unistr(%q) = %q, %v ; attendu %q", in, got, err, want)
		}
	}
	if _, err := Unistr(`\U00110000`); err == nil {
		t.Error("un point de code hors plage doit échouer comme chr() en Python")
	}
}

func TestExpectedRowsCountsInsertStatementsPerTable(t *testing.T) {
	sql := "INSERT INTO `a` (x) VALUES (1);\nINSERT INTO `a` (x) VALUES (2);\n/* INSERT INTO `c` */\nINSERT INTO `b` (y) VALUES (1);\n"
	got := ExpectedRows(sql)
	if got["a"] != 2 || got["b"] != 1 || len(got) != 2 {
		t.Errorf("ExpectedRows = %v", got)
	}
}
