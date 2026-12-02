package main

import "testing"

// kinds returns one entry per span: its kind and text.
func kinds(lang *language, line string, inComment bool) ([]tokenKind, []string, bool) {
	spans, ends := tokenize(lang, line, inComment)
	rs := []rune(line)
	var ks []tokenKind
	var texts []string
	ks = make([]tokenKind, 0, len(spans))
	texts = make([]string, 0, len(spans))
	for _, s := range spans {
		ks = append(ks, s.kind)
		texts = append(texts, string(rs[s.start:s.start+s.length]))
	}
	return ks, texts, ends
}

func TestTokenizeGo(t *testing.T) {
	ks, texts, ends := kinds(languages["go"], "package main", false)
	if ends {
		t.Fatal("plain line ended in a comment")
	}
	if len(ks) != 2 || ks[0] != tokKeyword || texts[0] != "package" || ks[1] != tokNone {
		t.Fatalf("got %v %v", ks, texts)
	}

	ks, texts, _ = kinds(languages["go"], `x := "hi" // note`, false)
	want := []tokenKind{tokNone, tokPunctuation, tokOperator, tokString, tokComment}
	if len(ks) != len(want) {
		t.Fatalf("spans %v %v", ks, texts)
	}
	for i := range want {
		if ks[i] != want[i] {
			t.Fatalf("span %d: kind %v, want %v (%v)", i, ks[i], want[i], texts)
		}
	}

	ks, texts, _ = kinds(languages["go"], "func parse(x int) {", false)
	if ks[0] != tokKeyword || texts[0] != "func" {
		t.Fatalf("func not a keyword: %v %v", ks, texts)
	}
	if ks[1] != tokFunction || texts[1] != "parse" {
		t.Fatalf("call not a function: %v %v", ks, texts)
	}
}

func TestTokenizeBlockComment(t *testing.T) {
	ks, texts, ends := kinds(languages["go"], "a /* start", false)
	if !ends {
		t.Fatal("open comment not remembered")
	}
	if ks[len(ks)-1] != tokComment || texts[len(texts)-1] != "/* start" {
		t.Fatalf("got %v %v", ks, texts)
	}

	ks, texts, ends = kinds(languages["go"], "still */ x", true)
	if ends {
		t.Fatal("closed comment reported open")
	}
	if ks[0] != tokComment || texts[0] != "still */" {
		t.Fatalf("got %v %v", ks, texts)
	}
}

func TestTokenizePython(t *testing.T) {
	_, texts, _ := kinds(languages["python"], `def f(x): return "a"`, false)
	if texts[0] != "def" {
		t.Fatalf("got %v", texts)
	}
	_, texts, _ = kinds(languages["python"], `s = """a"""`, false)
	if texts[len(texts)-1] != `"""a"""` {
		t.Fatalf("triple quote not taken whole: %v", texts)
	}
}

func TestTokenizeMarkup(t *testing.T) {
	ks, texts, _ := kinds(languages["markup"], `<a href="x">`, false)
	found := map[tokenKind]bool{}
	colored := ""
	for i, k := range ks {
		if k == tokNone {
			continue
		}
		colored += texts[i]
		found[k] = true
	}
	if !found[tokTag] || !found[tokAttribute] || !found[tokString] {
		t.Fatalf("kinds %v (%q)", ks, colored)
	}
	if colored != `<ahref"x"` {
		t.Fatalf("colored text %q", colored)
	}
}

func TestLanguageFor(t *testing.T) {
	for path, want := range map[string]string{
		"main.go": "go", "script.py": "python", "app.tsx": "ts",
		"README.md": "markdown", "page.html": "markup", "x.unknown": "",
	} {
		lang := languageFor(path)
		if want == "" {
			if lang != nil {
				t.Errorf("%s: got %s, want plain text", path, lang.name)
			}
			continue
		}
		if lang == nil || lang.name != want {
			t.Errorf("%s: got %v, want %s", path, lang, want)
		}
	}
}

func TestPaletteFor(t *testing.T) {
	if got := paletteFor("One Dark", false).background; got != "#282c34" {
		t.Fatalf("named palette not used: %s", got)
	}
	if light, dark := paletteFor("Default", false), paletteFor("Default", true); light.background == dark.background {
		t.Fatal("default palette ignores the theme")
	}
	if got := paletteFor("nope", false).background; got == "" {
		t.Fatal("unknown palette has no fallback")
	}
}

func TestPaletteTokens(t *testing.T) {
	for name, p := range palettes {
		for _, k := range []tokenKind{tokKeyword, tokString, tokComment, tokNumber} {
			if p.tokens[k] == "" {
				t.Fatalf("%s: no color for token %v", name, k)
			}
		}
	}
}
