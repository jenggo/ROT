package main

import (
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf16"

	qt "github.com/mappu/miqt/qt6"
)

// language describes what a file is written in: its extensions, how its
// comments and strings are delimited, and which words are keywords.
type language struct {
	keywords    map[string]bool
	types       map[string]bool
	constants   map[string]bool
	name        string
	lineComment string
	blockOpen   string
	blockClose  string
	quotes      string
	exts        []string
	form        langForm
	triple      bool
	upperTypes  bool
}

// langForm picks the rules a language is scanned with.
type langForm int

const (
	formCode langForm = iota
	formMarkup
	formMarkdown
)

const quotesCode = "\"'`"

// words builds a word set.
func words(ws ...string) map[string]bool {
	m := make(map[string]bool, len(ws))
	for _, w := range ws {
		m[w] = true
	}
	return m
}

var languages = map[string]*language{
	"go": {
		exts: []string{".go"},
		keywords: words(
			"break", "case", "chan", "const", "continue", "default", "defer", "else",
			"fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
			"map", "package", "range", "return", "select", "struct", "switch", "type", "var",
		),
		types: words(
			"any", "bool", "byte", "complex64", "complex128", "error", "float32",
			"float64", "int", "int8", "int16", "int32", "int64", "rune", "string",
			"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		),
		constants:   words("true", "false", "iota", "nil"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: quotesCode,
		upperTypes: true,
	},
	"python": {
		exts: []string{".py", ".pyi"},
		keywords: words(
			"and", "as", "assert", "async", "await", "break", "class", "continue",
			"def", "del", "elif", "else", "except", "finally", "for", "from",
			"global", "if", "import", "in", "is", "lambda", "nonlocal", "not", "or",
			"pass", "raise", "return", "try", "while", "with", "yield",
		),
		types:       words("bool", "bytes", "dict", "float", "int", "list", "object", "set", "str", "tuple"),
		constants:   words("None", "True", "False", "self"),
		lineComment: "#", quotes: "\"'", triple: true,
	},
	"js": {
		exts: []string{".js", ".jsx", ".mjs", ".cjs"},
		keywords: words(
			"async", "await", "break", "case", "catch", "class", "const", "continue",
			"debugger", "default", "delete", "do", "else", "export", "extends",
			"finally", "for", "from", "function", "if", "import", "in", "instanceof",
			"let", "new", "of", "return", "static", "super", "switch", "this", "throw",
			"try", "typeof", "var", "void", "while", "yield",
		),
		types:       words("Array", "Boolean", "Map", "Number", "Object", "Promise", "Set", "String", "Symbol"),
		constants:   words("false", "null", "true", "undefined"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: quotesCode,
	},
	"ts": {
		exts: []string{".ts", ".tsx"},
		keywords: words(
			"abstract", "as", "async", "await", "break", "case", "catch", "class",
			"const", "continue", "declare", "default", "delete", "do", "else", "enum",
			"export", "extends", "finally", "for", "from", "function", "if",
			"implements", "import", "in", "instanceof", "interface", "keyof", "let",
			"namespace", "new", "of", "private", "protected", "public", "readonly",
			"return", "static", "super", "switch", "this", "throw", "try", "type",
			"typeof", "var", "void", "while", "yield",
		),
		types:       words("Array", "Boolean", "Map", "Number", "Object", "Promise", "Set", "String", "Symbol"),
		constants:   words("false", "null", "true", "undefined"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: quotesCode,
	},
	"rust": {
		exts: []string{".rs"},
		keywords: words(
			"as", "async", "await", "break", "const", "continue", "crate", "dyn",
			"else", "enum", "extern", "fn", "for", "if", "impl", "in", "let", "loop",
			"match", "mod", "move", "mut", "pub", "ref", "return", "self", "static",
			"struct", "super", "trait", "type", "unsafe", "use", "where", "while",
		),
		types: words(
			"bool", "char", "f32", "f64", "i8", "i16", "i32", "i64", "i128", "isize",
			"str", "u8", "u16", "u32", "u64", "u128", "usize", "Box", "Option",
			"Result", "String", "Vec",
		),
		constants:   words("false", "true", "None", "Some", "Ok", "Err"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
		upperTypes: true,
	},
	"c": {
		exts: []string{".c", ".h"},
		keywords: words(
			"auto", "break", "case", "const", "continue", "default", "do", "else",
			"enum", "extern", "for", "goto", "if", "inline", "register", "return",
			"signed", "sizeof", "static", "struct", "switch", "typedef", "union",
			"unsigned", "volatile", "while",
		),
		types:       words("char", "double", "float", "int", "long", "short", "void", "size_t"),
		constants:   words("NULL", "true", "false"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
	},
	"cpp": {
		exts: []string{".cpp", ".cc", ".cxx", ".hpp", ".hh", ".hxx"},
		keywords: words(
			"alignas", "alignof", "auto", "break", "case", "catch", "class", "const",
			"constexpr", "continue", "default", "delete", "do", "else", "enum",
			"explicit", "extern", "for", "friend", "goto", "if", "inline", "namespace",
			"new", "operator", "override", "private", "protected", "public", "return",
			"static", "struct", "switch", "template", "throw", "try", "typedef",
			"typename", "union", "using", "virtual", "volatile", "while",
		),
		types: words(
			"bool", "char", "double", "float", "int", "long", "short", "void",
			"size_t", "string", "vector",
		),
		constants:   words("nullptr", "NULL", "true", "false"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
		upperTypes: true,
	},
	"java": {
		exts: []string{".java"},
		keywords: words(
			"abstract", "assert", "break", "case", "catch", "class", "continue",
			"default", "do", "else", "enum", "extends", "final", "finally", "for",
			"if", "implements", "import", "instanceof", "interface", "native", "new",
			"package", "private", "protected", "public", "record", "return", "static",
			"strictfp", "super", "switch", "synchronized", "this", "throw", "throws",
			"transient", "try", "var", "volatile", "while",
		),
		types:       words("boolean", "byte", "char", "double", "float", "int", "long", "short", "void"),
		constants:   words("null", "true", "false"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
		upperTypes: true,
	},
	"csharp": {
		exts: []string{".cs"},
		keywords: words(
			"abstract", "async", "await", "break", "case", "catch", "class", "const",
			"continue", "default", "delegate", "do", "else", "enum", "event", "finally",
			"for", "foreach", "if", "implements", "in", "interface", "internal", "is",
			"lock", "namespace", "new", "out", "override", "params", "private",
			"protected", "public", "readonly", "record", "ref", "return", "sealed",
			"static", "struct", "switch", "this", "throw", "try", "using", "var",
			"virtual", "while",
		),
		types: words(
			"bool", "byte", "decimal", "double", "float", "int", "long", "object",
			"short", "string", "uint", "ulong", "void",
		),
		constants:   words("null", "true", "false"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
		upperTypes: true,
	},
	"kotlin": {
		exts: []string{".kt", ".kts"},
		keywords: words(
			"as", "break", "by", "catch", "class", "companion", "constructor", "continue",
			"data", "do", "else", "enum", "finally", "for", "fun", "if", "in", "init",
			"interface", "is", "lateinit", "object", "override", "package", "private",
			"protected", "public", "return", "sealed", "super", "suspend", "this",
			"throw", "try", "typealias", "val", "var", "when", "while",
		),
		types:       words("Any", "Boolean", "Byte", "Double", "Float", "Int", "Long", "Short", "String", "Unit"),
		constants:   words("null", "true", "false"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
		triple: true,
	},
	"swift": {
		exts: []string{".swift"},
		keywords: words(
			"as", "async", "await", "break", "case", "catch", "class", "continue",
			"defer", "do", "else", "enum", "extension", "fallthrough", "for", "func",
			"guard", "if", "import", "in", "init", "inout", "internal", "let", "open",
			"private", "protocol", "public", "repeat", "return", "self", "static",
			"struct", "subscript", "switch", "throw", "throws", "try", "var", "where",
			"while",
		),
		types:       words("Any", "Bool", "Double", "Float", "Int", "String", "Void"),
		constants:   words("nil", "true", "false"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
		triple:     true,
		upperTypes: true,
	},
	"php": {
		exts: []string{".php"},
		keywords: words(
			"abstract", "and", "as", "break", "case", "catch", "class", "const",
			"continue", "declare", "default", "do", "echo", "else", "elseif", "extends",
			"final", "finally", "for", "foreach", "function", "global", "if",
			"implements", "include", "instanceof", "interface", "namespace", "new",
			"or", "private", "protected", "public", "require", "return", "static",
			"switch", "throw", "trait", "try", "use", "while", "yield",
		),
		types:       words("array", "bool", "float", "int", "object", "string"),
		constants:   words("null", "true", "false"),
		lineComment: "//", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
	},
	"ruby": {
		exts: []string{".rb"},
		keywords: words(
			"begin", "break", "case", "class", "def", "do", "else", "elsif", "end",
			"ensure", "for", "if", "in", "module", "next", "unless", "until", "when",
			"while", "yield",
		),
		constants:   words("nil", "true", "false", "self"),
		lineComment: "#", quotes: "\"'",
	},
	"sh": {
		exts: []string{".sh", ".bash", ".zsh"},
		keywords: words(
			"case", "do", "done", "elif", "else", "esac", "fi", "for", "function",
			"if", "in", "return", "then", "until", "while",
		),
		constants:   words("true", "false"),
		lineComment: "#", quotes: "\"'",
	},
	"sql": {
		exts: []string{".sql"},
		keywords: words(
			"add", "all", "alter", "and", "as", "asc", "begin", "by", "case", "column",
			"commit", "create", "delete", "desc", "distinct", "drop", "else", "end",
			"from", "group", "having", "in", "index", "inner", "insert", "into", "join",
			"left", "limit", "not", "offset", "on", "or", "order", "outer", "primary",
			"right", "rollback", "select", "set", "table", "then", "union", "unique",
			"update", "values", "view", "when", "where",
		),
		types:       words("bigint", "boolean", "date", "decimal", "float", "int", "integer", "json", "numeric", "text", "timestamp", "varchar"),
		constants:   words("null", "true", "false"),
		lineComment: "--", blockOpen: "/*", blockClose: "*/", quotes: "'\"",
	},
	"lua": {
		exts: []string{".lua"},
		keywords: words(
			"and", "break", "do", "else", "elseif", "end", "for", "function", "if",
			"in", "local", "not", "or", "repeat", "return", "then", "until", "while",
		),
		constants:   words("nil", "true", "false", "self"),
		lineComment: "--", blockOpen: "--[[", blockClose: "]]", quotes: "\"'",
	},
	"json": {
		exts: []string{".json"}, constants: words("true", "false", "null"), quotes: "\"",
	},
	"yaml": {
		exts: []string{".yaml", ".yml"}, constants: words("true", "false", "null", "yes", "no"),
		lineComment: "#", quotes: "\"'",
	},
	"toml": {
		exts: []string{".toml", ".ini", ".conf", ".cfg"}, constants: words("true", "false"),
		lineComment: "#", quotes: "\"'",
	},
	"css": {
		exts:        []string{".css", ".scss", ".less"},
		keywords:    words("important", "media", "import", "keyframes", "supports"),
		lineComment: "", blockOpen: "/*", blockClose: "*/", quotes: "\"'",
	},
	"markup": {
		exts: []string{".html", ".htm", ".xml", ".svg", ".xhtml"}, form: formMarkup,
		blockOpen: "<!--", blockClose: "-->", quotes: "\"'",
	},
	"markdown": {
		exts: []string{".md", ".markdown", ".mdown"}, form: formMarkdown,
	},
}

// extLanguages maps a file extension to its language, built once.
var extLanguages map[string]*language

func init() {
	extLanguages = make(map[string]*language, len(languages))
	for name, lang := range languages {
		lang.name = name
		for _, ext := range lang.exts {
			extLanguages[ext] = lang
		}
	}
}

// languageFor returns the language of path, or nil for plain text.
func languageFor(path string) *language {
	return extLanguages[strings.ToLower(filepath.Ext(path))]
}

// span is a run of characters that gets one token color, in rune offsets.
type span struct {
	start, length int
	kind          tokenKind
}

// tokenize returns the colored spans of one line. inComment says the line
// starts inside a block comment, and the second result says the line ends in
// one.
func tokenize(lang *language, line string, inComment bool) ([]span, bool) {
	if lang == nil {
		return nil, false
	}
	switch lang.form {
	case formMarkdown:
		return markdownSpans(line), false
	case formMarkup:
		return markupSpans(lang, line, inComment)
	case formCode:
	}
	rs := []rune(line)
	var spans []span
	i := 0
	if inComment {
		n, closed := blockCommentTail(lang, rs, 0)
		spans = append(spans, span{0, n, tokComment})
		if !closed {
			return spans, true
		}
		i = n
	}
	for i < len(rs) {
		next, ends, done := scanCode(lang, rs, i, &spans)
		if done {
			return spans, ends
		}
		i = next
	}
	return spans, false
}

// scanCode adds the span at i to spans and returns the next index. done says
// the rest of the line is a comment, ends whether the line ends in a block
// comment.
func scanCode(lang *language, rs []rune, i int, spans *[]span) (next int, ends, done bool) {
	switch {
	case lang.blockOpen != "" && hasPrefixRunes(rs, i, lang.blockOpen):
		n, closed := blockCommentTail(lang, rs, i)
		*spans = append(*spans, span{i, n, tokComment})
		if !closed {
			return 0, true, true
		}
		return i + n, false, false
	case lang.lineComment != "" && hasPrefixRunes(rs, i, lang.lineComment):
		*spans = append(*spans, span{i, len(rs) - i, tokComment})
		return 0, false, true
	case strings.ContainsRune(lang.quotes, rs[i]):
		n := scanString(rs, i, lang.triple)
		*spans = append(*spans, span{i, n, tokString})
		return i + n, false, false
	case unicode.IsDigit(rs[i]):
		n := scanNumber(rs, i)
		*spans = append(*spans, span{i, n, tokNumber})
		return i + n, false, false
	case isIdentStart(rs[i]):
		n := scanIdent(rs, i)
		word := string(rs[i : i+n])
		*spans = append(*spans, span{i, n, classify(lang, word, rs, i+n)})
		return i + n, false, false
	case isOperator(rs[i]):
		*spans = append(*spans, span{i, 1, tokOperator})
	case isPunctuation(rs[i]):
		*spans = append(*spans, span{i, 1, tokPunctuation})
	}
	return i + 1, false, false
}

// blockCommentTail returns the length of the comment starting at i, and
// whether it closes on this line.
func blockCommentTail(lang *language, rs []rune, i int) (int, bool) {
	from := i
	if lang.blockOpen != "" && hasPrefixRunes(rs, i, lang.blockOpen) {
		from = i + len([]rune(lang.blockOpen))
	}
	end := indexRunes(rs, lang.blockClose, from)
	if end < 0 {
		return len(rs) - i, false
	}
	return end + len([]rune(lang.blockClose)) - i, true
}

// classify names the kind of an identifier.
func classify(lang *language, word string, rs []rune, next int) tokenKind {
	switch {
	case lang.keywords[word]:
		return tokKeyword
	case lang.constants[word]:
		return tokConstant
	case lang.types[word]:
		return tokType
	case lang.upperTypes && unicode.IsUpper([]rune(word)[0]):
		return tokType
	}
	for j := next; j < len(rs); j++ {
		if unicode.IsSpace(rs[j]) {
			continue
		}
		if rs[j] == '(' {
			return tokFunction
		}
		break
	}
	return tokNone
}

// markdownSpans colors headings, code and links in a Markdown line.
func markdownSpans(line string) []span {
	rs := []rune(line)
	trimmed := strings.TrimLeft(line, " ")
	lead := len(rs) - len([]rune(trimmed))
	if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "```") {
		return []span{{lead, len(rs) - lead, tokHeading}}
	}
	var spans []span
	for i := 0; i < len(rs); i++ {
		switch rs[i] {
		case '`':
			if end := indexRunes(rs, "`", i+1); end >= 0 {
				spans = append(spans, span{i, end + 1 - i, tokString})
				i = end
			}
		case '[':
			if end := indexRunes(rs, "]", i+1); end >= 0 {
				spans = append(spans, span{i, end + 1 - i, tokLink})
				i = end
			}
		}
	}
	return spans
}

// markupSpans colors tags, attributes and comments in HTML or XML.
func markupSpans(lang *language, line string, inComment bool) ([]span, bool) {
	rs := []rune(line)
	var spans []span
	i := 0
	if inComment {
		n, closed := blockCommentTail(lang, rs, 0)
		spans = append(spans, span{0, n, tokComment})
		if !closed {
			return spans, true
		}
		i = n
	}
	for i < len(rs) {
		switch {
		case hasPrefixRunes(rs, i, lang.blockOpen):
			n, closed := blockCommentTail(lang, rs, i)
			spans = append(spans, span{i, n, tokComment})
			if !closed {
				return spans, true
			}
			i += n
		case rs[i] == '<':
			end := indexRunes(rs, ">", i+1)
			if end < 0 {
				end = len(rs) - 1
			}
			spans = append(spans, tagSpans(rs, i, end)...)
			i = end + 1
		case strings.ContainsRune(lang.quotes, rs[i]):
			n := scanString(rs, i, false)
			spans = append(spans, span{i, n, tokString})
			i += n
		default:
			i++
		}
	}
	return spans, false
}

// tagSpans colors one tag from its opening < to its closing >.
func tagSpans(rs []rune, open, end int) []span {
	spans := []span{{open, 1, tokPunctuation}}
	i := skipSet(rs, open+1, end, "/!?")
	if name := wordEnd(rs, i, end, " \t/"); name > i {
		spans = append(spans, span{i, name - i, tokTag})
		i = name
	}
	for {
		i = skipSet(rs, i, end, " \t=")
		if i >= end {
			return spans
		}
		if rs[i] == '"' || rs[i] == '\'' {
			n := min(scanString(rs, i, false), end-i)
			spans = append(spans, span{i, n, tokString})
			i += n
			continue
		}
		stop := wordEnd(rs, i, end, " \t=")
		if stop == i {
			return spans
		}
		spans = append(spans, span{i, stop - i, tokAttribute})
		i = stop
	}
}

// skipSet returns the first index at or after i whose rune is not in set.
func skipSet(rs []rune, i, end int, set string) int {
	for i < end && strings.ContainsRune(set, rs[i]) {
		i++
	}
	return i
}

// wordEnd returns the first index at or after i whose rune is in stops.
func wordEnd(rs []rune, i, end int, stops string) int {
	for i < end && !strings.ContainsRune(stops, rs[i]) {
		i++
	}
	return i
}

// highlighter colors one editor document.
type highlighter struct {
	qt_  *qt.QSyntaxHighlighter
	lang *language
	pal  *palette
}

// newHighlighter attaches a highlighter for lang to doc.
func newHighlighter(doc *qt.QTextDocument, lang *language, pal *palette) *highlighter {
	h := &highlighter{lang: lang, pal: pal}
	h.qt_ = qt.NewQSyntaxHighlighter2(doc)
	h.qt_.OnHighlightBlock(h.highlight)
	h.qt_.Rehighlight()
	return h
}

// setPalette re-colors the document with another palette.
func (h *highlighter) setPalette(pal *palette) {
	h.pal = pal
	h.qt_.Rehighlight()
}

// setLanguage re-colors the document as another language.
func (h *highlighter) setLanguage(lang *language) {
	h.lang = lang
	h.qt_.Rehighlight()
}

// highlight colors the spans of one block.
func (h *highlighter) highlight(text string) {
	spans, inComment := tokenize(h.lang, text, h.qt_.PreviousBlockState() == 1)
	if inComment {
		h.qt_.SetCurrentBlockState(1)
	} else {
		h.qt_.SetCurrentBlockState(0)
	}
	rs := []rune(text)
	u16 := make([]int, len(rs)+1)
	for i, r := range rs {
		u16[i+1] = u16[i] + utf16.RuneLen(r)
	}
	for _, s := range spans {
		color, ok := h.pal.tokens[s.kind]
		if !ok || s.length == 0 {
			continue
		}
		format := qt.NewQTextCharFormat()
		format.SetForeground(qt.NewQBrush3(qt.NewQColor6(color)))
		if s.kind == tokComment && h.pal.italicComments {
			format.SetFontItalic(true)
		}
		h.qt_.SetFormat(u16[s.start], u16[s.start+s.length]-u16[s.start], format)
	}
}

// hasPrefixRunes reports whether rs[i:] starts with s.
func hasPrefixRunes(rs []rune, i int, s string) bool {
	sub := []rune(s)
	if i+len(sub) > len(rs) {
		return false
	}
	return string(rs[i:i+len(sub)]) == s
}

// indexRunes returns the rune index of s in rs at or after from, or -1.
func indexRunes(rs []rune, s string, from int) int {
	sub := []rune(s)
	if len(sub) == 0 || from >= len(rs) {
		return -1
	}
	for i := from; i+len(sub) <= len(rs); i++ {
		if string(rs[i:i+len(sub)]) == s {
			return i
		}
	}
	return -1
}

// scanString returns the length of the string starting at i.
func scanString(rs []rune, i int, triple bool) int {
	quote := rs[i]
	if triple && i+2 < len(rs) && rs[i+1] == quote && rs[i+2] == quote {
		tripleQuote := string(rs[i : i+3])
		for j := i + 3; j+3 <= len(rs); j++ {
			if string(rs[j:j+3]) == tripleQuote {
				return j + 3 - i
			}
		}
		return len(rs) - i
	}
	for j := i + 1; j < len(rs); j++ {
		if rs[j] == '\\' {
			j++
			continue
		}
		if rs[j] == quote {
			return j + 1 - i
		}
	}
	return len(rs) - i
}

// scanNumber returns the length of the number starting at i.
func scanNumber(rs []rune, i int) int {
	j := i
	for j < len(rs) && (unicode.IsDigit(rs[j]) || unicode.IsLetter(rs[j]) || rs[j] == '.' || rs[j] == '_') {
		j++
	}
	return j - i
}

// scanIdent returns the length of the identifier starting at i.
func scanIdent(rs []rune, i int) int {
	j := i + 1
	for j < len(rs) && isIdentPart(rs[j]) {
		j++
	}
	return j - i
}

func isIdentStart(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r)
}

func isIdentPart(r rune) bool {
	return isIdentStart(r) || unicode.IsDigit(r)
}

func isOperator(r rune) bool {
	return strings.ContainsRune("+-*/%=<>!&|^~?", r)
}

func isPunctuation(r rune) bool {
	return strings.ContainsRune("(){}[];:,.", r)
}
