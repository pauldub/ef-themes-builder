package pkg

// Theme represents a complete ef-theme
type Theme struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Mode        string            `json:"mode"` // "light" or "dark"
	Palette     map[string]string `json:"palette"`
}

// ZedTheme represents a theme in Zed's JSON format
type ZedTheme struct {
	Name       string     `json:"name"`
	Author     string     `json:"author"`
	Themes     []ZedStyle `json:"themes"`
}

// ZedStyle represents the actual theme definition
type ZedStyle struct {
	Name         string                 `json:"name"`
	Appearance   string                 `json:"appearance"`
	Style        ZedColors              `json:"style"`
}

// ZedColors contains all color definitions for Zed
type ZedColors struct {
	Border              string            `json:"border"`
	BorderVariant       string            `json:"border.variant"`
	BorderFocused       string            `json:"border.focused"`
	BorderSelected      string            `json:"border.selected"`
	BorderTransparent   string            `json:"border.transparent"`
	BorderDisabled      string            `json:"border.disabled"`
	ElevatedSurface     string            `json:"elevated_surface.background"`
	Surface             string            `json:"surface.background"`
	Background          string            `json:"background"`
	ElementBackground   string            `json:"element.background"`
	ElementHover        string            `json:"element.hover"`
	ElementActive       string            `json:"element.active"`
	ElementSelected     string            `json:"element.selected"`
	ElementDisabled     string            `json:"element.disabled"`
	DropTargetBg        string            `json:"drop_target.background"`
	GhostElementBg      string            `json:"ghost_element.background"`
	GhostElementHover   string            `json:"ghost_element.hover"`
	GhostElementActive  string            `json:"ghost_element.active"`
	GhostElementSelected string           `json:"ghost_element.selected"`
	GhostElementDisabled string           `json:"ghost_element.disabled"`
	Text                string            `json:"text"`
	TextMuted           string            `json:"text.muted"`
	TextPlaceholder     string            `json:"text.placeholder"`
	TextDisabled        string            `json:"text.disabled"`
	TextAccent          string            `json:"text.accent"`
	IconDefault         string            `json:"icon"`
	IconMuted           string            `json:"icon.muted"`
	IconDisabled        string            `json:"icon.disabled"`
	IconPlaceholder     string            `json:"icon.placeholder"`
	IconAccent          string            `json:"icon.accent"`
	StatusBarBg         string            `json:"status_bar.background"`
	TitleBarBg          string            `json:"title_bar.background"`
	ToolbarBg           string            `json:"toolbar.background"`
	TabBarBg            string            `json:"tab_bar.background"`
	TabInactiveBg       string            `json:"tab.inactive_background"`
	TabActiveBg         string            `json:"tab.active_background"`
	SearchMatchBg       string            `json:"search.match_background"`
	PanelBg             string            `json:"panel.background"`
	PanelFocusedBorder  string            `json:"panel.focused_border"`
	PaneBg              string            `json:"pane.focused_border"`
	ScrollbarThumb      string            `json:"scrollbar.thumb.background"`
	ScrollbarThumbHover string            `json:"scrollbar.thumb.hover_background"`
	ScrollbarThumbBorder string           `json:"scrollbar.thumb.border"`
	ScrollbarTrack      string            `json:"scrollbar.track.background"`
	ScrollbarTrackBorder string           `json:"scrollbar.track.border"`
	EditorBg            string            `json:"editor.background"`
	EditorGutterBg      string            `json:"editor.gutter.background"`
	EditorSubheaderBg   string            `json:"editor.subheader.background"`
	EditorActiveLineBg  string            `json:"editor.active_line.background"`
	EditorHighlightedLineBg string        `json:"editor.highlighted_line.background"`
	EditorLineBg        string            `json:"editor.line_number"`
	EditorActiveLineFg  string            `json:"editor.active_line_number"`
	EditorInvisibles    string            `json:"editor.invisible"`
	EditorWrap          string            `json:"editor.wrap_guide"`
	EditorActiveWrap    string            `json:"editor.active_wrap_guide"`
	EditorDocumentHighlightReadBg string  `json:"editor.document_highlight.read_background"`
	EditorDocumentHighlightWriteBg string `json:"editor.document_highlight.write_background"`
	TerminalBg          string            `json:"terminal.background"`
	TerminalFg          string            `json:"terminal.foreground"`
	TerminalBright      string            `json:"terminal.bright_foreground"`
	TerminalDim         string            `json:"terminal.dim_foreground"`
	TerminalANSI        map[string]string `json:"terminal.ansi"`
	TerminalBrightANSI  map[string]string `json:"terminal.bright_ansi"`
	LinkTextHover       string            `json:"link_text.hover"`
	ConflictBg          string            `json:"conflict.background"`
	ConflictBorder      string            `json:"conflict.border"`
	CreatedBg           string            `json:"created.background"`
	CreatedBorder       string            `json:"created.border"`
	DeletedBg           string            `json:"deleted.background"`
	DeletedBorder       string            `json:"deleted.border"`
	ErrorBg             string            `json:"error.background"`
	ErrorBorder         string            `json:"error.border"`
	HiddenBg            string            `json:"hidden.background"`
	HiddenBorder        string            `json:"hidden.border"`
	HintBg              string            `json:"hint.background"`
	HintBorder          string            `json:"hint.border"`
	IgnoredBg           string            `json:"ignored.background"`
	IgnoredBorder       string            `json:"ignored.border"`
	InfoBg              string            `json:"info.background"`
	InfoBorder          string            `json:"info.border"`
	ModifiedBg          string            `json:"modified.background"`
	ModifiedBorder      string            `json:"modified.border"`
	PredictiveBg        string            `json:"predictive.background"`
	PredictiveBorder    string            `json:"predictive.border"`
	RenamedBg           string            `json:"renamed.background"`
	RenamedBorder       string            `json:"renamed.border"`
	SuccessBg           string            `json:"success.background"`
	SuccessBorder       string            `json:"success.border"`
	UnreachableBg       string            `json:"unreachable.background"`
	UnreachableBorder   string            `json:"unreachable.border"`
	WarningBg           string            `json:"warning.background"`
	WarningBorder       string            `json:"warning.border"`
	Players             []PlayerColors    `json:"players"`
	Syntax              ZedSyntax         `json:"syntax"`
}

// ZedSyntax represents syntax highlighting colors
type ZedSyntax struct {
	Attribute     ZedSyntaxStyle `json:"attribute"`
	Boolean       ZedSyntaxStyle `json:"boolean"`
	Comment       ZedSyntaxStyle `json:"comment"`
	CommentDoc    ZedSyntaxStyle `json:"comment.doc"`
	Constant      ZedSyntaxStyle `json:"constant"`
	Constructor   ZedSyntaxStyle `json:"constructor"`
	Embedded      ZedSyntaxStyle `json:"embedded"`
	Emphasis      ZedSyntaxStyle `json:"emphasis"`
	EmphasisStrong ZedSyntaxStyle `json:"emphasis.strong"`
	Enum          ZedSyntaxStyle `json:"enum"`
	Function      ZedSyntaxStyle `json:"function"`
	Hint          ZedSyntaxStyle `json:"hint"`
	Keyword       ZedSyntaxStyle `json:"keyword"`
	Label         ZedSyntaxStyle `json:"label"`
	LinkText      ZedSyntaxStyle `json:"link_text"`
	LinkURI       ZedSyntaxStyle `json:"link_uri"`
	Number        ZedSyntaxStyle `json:"number"`
	Operator      ZedSyntaxStyle `json:"operator"`
	Predictive    ZedSyntaxStyle `json:"predictive"`
	Preproc       ZedSyntaxStyle `json:"preproc"`
	Primary       ZedSyntaxStyle `json:"primary"`
	Property      ZedSyntaxStyle `json:"property"`
	Punctuation   ZedSyntaxStyle `json:"punctuation"`
	PunctuationBracket ZedSyntaxStyle `json:"punctuation.bracket"`
	PunctuationDelimiter ZedSyntaxStyle `json:"punctuation.delimiter"`
	PunctuationListMarker ZedSyntaxStyle `json:"punctuation.list_marker"`
	PunctuationSpecial ZedSyntaxStyle `json:"punctuation.special"`
	String        ZedSyntaxStyle `json:"string"`
	StringEscape  ZedSyntaxStyle `json:"string.escape"`
	StringRegex   ZedSyntaxStyle `json:"string.regex"`
	StringSpecial ZedSyntaxStyle `json:"string.special"`
	StringSpecialSymbol ZedSyntaxStyle `json:"string.special.symbol"`
	Tag           ZedSyntaxStyle `json:"tag"`
	TextLiteral   ZedSyntaxStyle `json:"text.literal"`
	Title         ZedSyntaxStyle `json:"title"`
	Type          ZedSyntaxStyle `json:"type"`
	TypeBuiltin   ZedSyntaxStyle `json:"type.builtin"`
	Variable      ZedSyntaxStyle `json:"variable"`
	VariableBuiltin ZedSyntaxStyle `json:"variable.builtin"`
	VariableParameter ZedSyntaxStyle `json:"variable.parameter"`
	VariableSpecial ZedSyntaxStyle `json:"variable.special"`
	Variant       ZedSyntaxStyle `json:"variant"`
}

// ZedSyntaxStyle represents a syntax style with color and font properties
type ZedSyntaxStyle struct {
	Color      string `json:"color,omitempty"`
	FontStyle  string `json:"font_style,omitempty"`
	FontWeight string `json:"font_weight,omitempty"`
}

// PlayerColors represents colors for collaborative editing players
type PlayerColors struct {
	Cursor     string `json:"cursor"`
	Background string `json:"background"`
	Selection  string `json:"selection"`
}