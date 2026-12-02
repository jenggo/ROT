package main

// tokenKind is a class of text the highlighter colors.
type tokenKind int

const tokNone tokenKind = -1

const (
	tokKeyword tokenKind = iota
	tokType
	tokFunction
	tokProperty
	tokConstant
	tokNumber
	tokString
	tokEscape
	tokComment
	tokOperator
	tokPunctuation
	tokTag
	tokAttribute
	tokHeading
	tokLink
	tokInserted
	tokDeleted
)

// palette is a syntax highlighting palette: the editor's base colors and the
// color of each token kind.
type palette struct {
	tokens                                  map[tokenKind]string
	background, text, lineNumber, selection string
	italicComments                          bool
}

// tokenOrder maps the colors a palette lists, in mygo's order, to the kinds
// this highlighter produces. Unused kinds are skipped but still consumed.
var tokenOrder = []tokenKind{
	tokKeyword, tokType, tokFunction, tokNone, tokProperty, tokConstant,
	tokNumber, tokString, tokEscape, tokNone, tokComment, tokOperator,
	tokPunctuation, tokTag, tokAttribute, tokNone, tokHeading, tokLink,
	tokNone, tokInserted, tokDeleted, tokNone,
}

// tokenColors maps hex colors, in tokenOrder, to token kinds.
func tokenColors(hexes ...string) map[tokenKind]string {
	m := make(map[tokenKind]string, len(hexes))
	for i, h := range hexes {
		if k := tokenOrder[i]; k != tokNone {
			m[k] = h
		}
	}
	return m
}

// palettes are the syntax highlighting palettes the settings offer.
var palettes = map[string]palette{
	"One Dark": {
		background: "#282c34", text: "#abb2bf",
		lineNumber: "#5c6370", selection: "#4097afef",
		italicComments: true,
		tokens: tokenColors(
			"#c678dd", "#e5c07b", "#61afef", "#e06c75", "#e06c75", "#d19a66",
			"#d19a66", "#98c379", "#56b6c2", "#98c379", "#5c6370", "#56b6c2",
			"#abb2bf", "#e06c75", "#d19a66", "#c678dd", "#e06c75", "#61afef",
			"#98c379", "#98c379", "#e06c75", "#e06c75",
		),
	},
	"Solarized Light": {
		background: "#fdf6e3", text: "#657b83",
		lineNumber: "#93a1a1", selection: "#33268bd2",
		italicComments: true,
		tokens: tokenColors(
			"#859900", "#b58900", "#268bd2", "#268bd2", "#268bd2", "#cb4b16",
			"#2aa198", "#2aa198", "#cb4b16", "#2aa198", "#93a1a1", "#859900",
			"#657b83", "#268bd2", "#b58900", "#cb4b16", "#cb4b16", "#268bd2",
			"#2aa198", "#859900", "#dc322f", "#dc322f",
		),
	},
	"Monokai": {
		background: "#272822", text: "#f8f8f2",
		lineNumber: "#75715e", selection: "#e649483e",
		tokens: tokenColors(
			"#f92672", "#66d9ef", "#a6e22e", "#f8f8f2", "#f8f8f2", "#ae81ff",
			"#ae81ff", "#e6db74", "#ae81ff", "#e6db74", "#75715e", "#f92672",
			"#f8f8f2", "#f92672", "#a6e22e", "#75715e", "#a6e22e", "#66d9ef",
			"#e6db74", "#a6e22e", "#f92672", "#f92672",
		),
	},
	"One Light": {
		background: "#fafafa", text: "#383a42",
		lineNumber: "#9d9d9f", selection: "#33526fff",
		italicComments: true,
		tokens: tokenColors(
			"#a626a4", "#c18401", "#4078f2", "#e45649", "#e45649", "#986801",
			"#986801", "#50a14f", "#0184bc", "#50a14f", "#a0a1a7", "#0184bc",
			"#383a42", "#e45649", "#986801", "#a626a4", "#e45649", "#4078f2",
			"#50a14f", "#50a14f", "#e45649", "#e45649",
		),
	},
	"GitHub Dark": {
		background: "#0d1117", text: "#c9d1d9",
		lineNumber: "#6e7681", selection: "#4d388bfd",
		tokens: tokenColors(
			"#ff7b72", "#ffa657", "#d2a8ff", "#ffa657", "#79c0ff", "#79c0ff",
			"#79c0ff", "#a5d6ff", "#79c0ff", "#a5d6ff", "#8b949e", "#ff7b72",
			"#c9d1d9", "#7ee787", "#79c0ff", "#ff7b72", "#ff7b72", "#a5d6ff",
			"#a5d6ff", "#7ee787", "#ff7b72", "#ff7b72",
		),
	},
	"GitHub Light": {
		background: "#ffffff", text: "#24292f",
		lineNumber: "#8c959f", selection: "#330969da",
		tokens: tokenColors(
			"#cf222e", "#953800", "#8250df", "#953800", "#0550ae", "#0550ae",
			"#0550ae", "#0a3069", "#0550ae", "#0a3069", "#6e7781", "#cf222e",
			"#24292f", "#116329", "#0550ae", "#cf222e", "#cf222e", "#0a3069",
			"#0a3069", "#116329", "#cf222e", "#cf222e",
		),
	},
	"Dracula": {
		background: "#282a36", text: "#f8f8f2",
		lineNumber: "#6272a4", selection: "#e644475a",
		italicComments: true,
		tokens: tokenColors(
			"#ff79c6", "#8be9fd", "#50fa7b", "#f8f8f2", "#f8f8f2", "#bd93f9",
			"#bd93f9", "#f1fa8c", "#ff79c6", "#f1fa8c", "#6272a4", "#ff79c6",
			"#f8f8f2", "#ff79c6", "#50fa7b", "#ff79c6", "#ff79c6", "#8be9fd",
			"#f1fa8c", "#50fa7b", "#ff5555", "#ff5555",
		),
	},
	"Nord": {
		background: "#2e3440", text: "#d8dee9",
		lineNumber: "#4c566a", selection: "#4088c0d0",
		tokens: tokenColors(
			"#81a1c1", "#8fbcbb", "#88c0d0", "#d8dee9", "#d8dee9", "#8fbcbb",
			"#b48ead", "#a3be8c", "#ebcb8b", "#a3be8c", "#616e88", "#81a1c1",
			"#eceff4", "#81a1c1", "#8fbcbb", "#5e81ac", "#8fbcbb", "#88c0d0",
			"#a3be8c", "#a3be8c", "#bf616a", "#bf616a",
		),
	},
	"Gruvbox Dark": {
		background: "#282828", text: "#ebdbb2",
		lineNumber: "#7c6f64", selection: "#e6504945",
		tokens: tokenColors(
			"#fb4934", "#fabd2f", "#b8bb26", "#83a598", "#83a598", "#d3869b",
			"#d3869b", "#b8bb26", "#fe8019", "#b8bb26", "#928374", "#fe8019",
			"#ebdbb2", "#fb4934", "#fabd2f", "#fb4934", "#fb4934", "#83a598",
			"#b8bb26", "#b8bb26", "#fb4934", "#fb4934",
		),
	},
	"Tokyo Night": {
		background: "#1a1b26", text: "#c0caf5",
		lineNumber: "#3b4261", selection: "#e6283457",
		tokens: tokenColors(
			"#bb9af7", "#2ac3de", "#7aa2f7", "#c0caf5", "#73daca", "#ff9e64",
			"#ff9e64", "#9ece6a", "#89ddff", "#9ece6a", "#565f89", "#89ddff",
			"#c0caf5", "#f7768e", "#e0af68", "#bb9af7", "#7aa2f7", "#7dcfff",
			"#9ece6a", "#9ece6a", "#f7768e", "#f7768e",
		),
	},
	"Solarized Dark": {
		background: "#002b36", text: "#839496",
		lineNumber: "#586e75", selection: "#40268bd2",
		italicComments: true,
		tokens: tokenColors(
			"#859900", "#b58900", "#268bd2", "#268bd2", "#268bd2", "#cb4b16",
			"#2aa198", "#2aa198", "#cb4b16", "#2aa198", "#586e75", "#859900",
			"#839496", "#268bd2", "#b58900", "#cb4b16", "#cb4b16", "#268bd2",
			"#2aa198", "#859900", "#dc322f", "#dc322f",
		),
	},
}

// paletteFor returns the palette named name, following the desktop's light or
// dark theme for the default one.
func paletteFor(name string, dark bool) palette {
	if p, ok := palettes[name]; ok {
		return p
	}
	if dark {
		return palettes["GitHub Dark"]
	}
	return palettes["GitHub Light"]
}
