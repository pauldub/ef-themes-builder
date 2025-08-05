package pkg

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ZedConverter converts ef-themes to Zed format
type ZedConverter struct{}

// NewZedConverter creates a new Zed converter
func NewZedConverter() *ZedConverter {
	return &ZedConverter{}
}

// Convert converts a Theme to Zed JSON format
func (c *ZedConverter) Convert(theme *Theme) (*ZedTheme, error) {
	if theme == nil {
		return nil, fmt.Errorf("theme cannot be nil")
	}

	// Create the Zed theme structure
	zedTheme := &ZedTheme{
		Name:   fmt.Sprintf("EF %s", strings.Title(theme.Name)),
		Author: "ef-themes (converted)",
		Themes: []ZedStyle{
			{
				Name:       theme.Name,
				Appearance: theme.Mode,
				Style:      c.buildZedColors(theme),
			},
		},
	}

	return zedTheme, nil
}

// ConvertToJSON converts a Theme to Zed JSON string
func (c *ZedConverter) ConvertToJSON(theme *Theme) (string, error) {
	zedTheme, err := c.Convert(theme)
	if err != nil {
		return "", err
	}

	jsonBytes, err := json.MarshalIndent(zedTheme, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal to JSON: %w", err)
	}

	return string(jsonBytes), nil
}

// ConvertFamily converts multiple themes into a unified Zed theme family
func (c *ZedConverter) ConvertFamily(themes []*Theme) (*ZedTheme, error) {
	if len(themes) == 0 {
		return nil, fmt.Errorf("no themes provided")
	}

	// Create the unified theme family
	zedTheme := &ZedTheme{
		Name:   "EF Themes",
		Author: "Paul d'Hubert (ef-themes-builder)",
		Themes: make([]ZedStyle, 0, len(themes)),
	}

	// Convert each theme as a variant
	for _, theme := range themes {
		style := ZedStyle{
			Name:       theme.Name,
			Appearance: theme.Mode,
			Style:      c.buildZedColors(theme),
		}
		zedTheme.Themes = append(zedTheme.Themes, style)
	}

	return zedTheme, nil
}

// ConvertFamilyToJSON converts a theme family to JSON string
func (c *ZedConverter) ConvertFamilyToJSON(zedTheme *ZedTheme) (string, error) {
	jsonBytes, err := json.MarshalIndent(zedTheme, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal family to JSON: %w", err)
	}

	return string(jsonBytes), nil
}

// buildZedColors creates the Zed color scheme from ef-theme palette
func (c *ZedConverter) buildZedColors(theme *Theme) ZedColors {
	p := theme.Palette
	
	// Helper to get color with fallback
	getColor := func(key, fallback string) string {
		if color, exists := p[key]; exists {
			return color
		}
		if fallback != "" {
			if color, exists := p[fallback]; exists {
				return color
			}
		}
		return "#000000" // Ultimate fallback
	}

	// Helper to add transparency to hex colors
	addTransparency := func(color, alpha string) string {
		if color == "transparent" || color == "" {
			return color
		}
		return color + alpha
	}

	return ZedColors{
		// Basic colors - improved hierarchy for better contrast
		Background:      getColor("bg-main", ""),
		Surface:         getColor("bg-dim", "bg-alt"),      // Use bg-dim for better contrast
		ElevatedSurface: getColor("bg-alt", "bg-active"),   // More pronounced elevation
		
		// Text colors - enhanced readability
		Text:            getColor("fg-main", ""),
		TextMuted:       getColor("fg-dim", "fg-alt"),
		TextPlaceholder: addTransparency(getColor("fg-dim", "fg-alt"), "80"),
		TextDisabled:    addTransparency(getColor("fg-dim", "fg-alt"), "60"),
		TextAccent:      getColor("link", "blue"),  // Use semantic link color
		
		// Border colors - improved visibility and semantic meaning
		Border:           getColor("border", "bg-active"),
		BorderVariant:    addTransparency(getColor("border", "bg-active"), "80"),
		BorderFocused:    getColor("link", "blue"),           // Use link color for focus
		BorderSelected:   getColor("info", "green-cooler"),   // Use info color for selection
		BorderTransparent: "transparent",
		BorderDisabled:   addTransparency(getColor("border", "bg-active"), "40"),
		
		// Element colors - better hierarchy and hover states
		ElementBackground: getColor("bg-alt", "bg-main"),
		ElementHover:      getColor("bg-hover", "bg-active"),
		ElementActive:     getColor("bg-active", ""),
		ElementSelected:   getColor("bg-region", "bg-active"),
		ElementDisabled:   addTransparency(getColor("bg-alt", "bg-main"), "60"),
		
		// Drop target
		DropTargetBg: getColor("bg-active", ""),
		
		// Ghost elements
		GhostElementBg:       getColor("bg-alt", ""),
		GhostElementHover:    getColor("bg-hover", "bg-active"),
		GhostElementActive:   getColor("bg-active", ""),
		GhostElementSelected: getColor("bg-region", "bg-active"),
		GhostElementDisabled: getColor("bg-dim", ""),
		
		// Icons
		IconDefault:     getColor("fg-main", ""),
		IconMuted:       getColor("fg-dim", ""),
		IconDisabled:    getColor("fg-dim", ""),
		IconPlaceholder: getColor("fg-dim", ""),
		IconAccent:      getColor("accent-0", "green"),
		
		// UI Components - enhanced visual separation
		StatusBarBg:   getColor("bg-mode-line", "bg-alt"),
		TitleBarBg:    getColor("bg-main", ""),
		ToolbarBg:     getColor("bg-dim", "bg-alt"),           // Use bg-dim for better contrast
		TabBarBg:      getColor("bg-dim", "bg-alt"),           // Consistent with toolbar
		TabInactiveBg: addTransparency(getColor("bg-alt", "bg-active"), "80"),
		TabActiveBg:   getColor("bg-main", ""),                // Active tab matches main background
		
		// Search - improved highlighting
		SearchMatchBg: getColor("bg-yellow-subtle", "bg-yellow-intense"),
		
		// Panel - better contrast and focus indication
		PanelBg:            getColor("bg-dim", "bg-alt"),       // Use bg-dim for panels
		PanelFocusedBorder: getColor("link", "blue"),          // Use link color for focus
		PaneBg:             getColor("bg-alt", "bg-active"),    // Fix pane background
		
		// Scrollbar
		ScrollbarThumb:      getColor("bg-active", ""),
		ScrollbarThumbHover: getColor("bg-hover", "bg-active"),
		ScrollbarThumbBorder: getColor("border", ""),
		ScrollbarTrack:      getColor("bg-alt", ""),
		ScrollbarTrackBorder: getColor("border", ""),
		
		// Editor - enhanced readability and visual cues
		EditorBg:           getColor("bg-main", ""),
		EditorGutterBg:     getColor("bg-dim", "bg-main"),     // Subtle gutter background
		EditorSubheaderBg:  getColor("bg-alt", ""),
		EditorActiveLineBg: getColor("bg-hl-line", "bg-active"),
		EditorHighlightedLineBg: addTransparency(getColor("bg-hl-line", "bg-active"), "60"),
		EditorLineBg:       addTransparency(getColor("fg-dim", ""), "40"),  // Line numbers
		EditorActiveLineFg: getColor("fg-intense", "fg-main"),   // Brighter active line number
		EditorInvisibles:   addTransparency(getColor("fg-dim", ""), "30"),
		EditorWrap:         addTransparency(getColor("border", "bg-active"), "50"),
		EditorActiveWrap:   getColor("border", "bg-active"),
		EditorDocumentHighlightReadBg:  addTransparency(getColor("bg-blue-subtle", "bg-active"), "80"),
		EditorDocumentHighlightWriteBg: addTransparency(getColor("bg-yellow-subtle", "bg-active"), "80"),
		
		// Terminal
		TerminalBg:      getColor("bg-main", ""),
		TerminalFg:      getColor("fg-main", ""),
		TerminalBright:  getColor("fg-intense", "fg-main"),
		TerminalDim:     getColor("fg-dim", ""),
		TerminalANSI: map[string]string{
			"black":   getColor("bg-term-black", "black"),
			"red":     getColor("red", ""),
			"green":   getColor("green", ""),
			"yellow":  getColor("yellow", ""),
			"blue":    getColor("blue", ""),
			"magenta": getColor("magenta", ""),
			"cyan":    getColor("cyan", ""),
			"white":   getColor("bg-term-white", "white"),
		},
		TerminalBrightANSI: map[string]string{
			"black":   getColor("bg-term-black-bright", "gray35"),
			"red":     getColor("red-warmer", "red"),
			"green":   getColor("green-warmer", "green"),
			"yellow":  getColor("yellow-warmer", "yellow"),
			"blue":    getColor("blue-warmer", "blue"),
			"magenta": getColor("magenta-warmer", "magenta"),
			"cyan":    getColor("cyan-warmer", "cyan"),
			"white":   getColor("bg-term-white-bright", "white"),
		},
		
		// Links
		LinkTextHover: getColor("link", "blue"),
		
		// Status colors
		ConflictBg:    getColor("bg-red-subtle", ""),
		ConflictBorder: getColor("red", ""),
		CreatedBg:     getColor("bg-green-subtle", ""),
		CreatedBorder: getColor("green", ""),
		DeletedBg:     getColor("bg-red-subtle", ""),
		DeletedBorder: getColor("red", ""),
		ErrorBg:       getColor("bg-err", "bg-red-subtle"),
		ErrorBorder:   getColor("err", "red"),
		HiddenBg:      getColor("bg-dim", ""),
		HiddenBorder:  getColor("fg-dim", ""),
		HintBg:        getColor("bg-info", "bg-blue-subtle"),
		HintBorder:    getColor("info", "blue"),
		IgnoredBg:     getColor("bg-dim", ""),
		IgnoredBorder: getColor("fg-dim", ""),
		InfoBg:        getColor("bg-info", "bg-blue-subtle"),
		InfoBorder:    getColor("info", "blue"),
		ModifiedBg:    getColor("bg-yellow-subtle", ""),
		ModifiedBorder: getColor("yellow", ""),
		PredictiveBg:  getColor("bg-completion", "bg-alt"),
		PredictiveBorder: getColor("accent-0", "green"),
		RenamedBg:     getColor("bg-cyan-subtle", ""),
		RenamedBorder: getColor("cyan", ""),
		SuccessBg:     getColor("bg-green-subtle", ""),
		SuccessBorder: getColor("green", ""),
		UnreachableBg: getColor("bg-dim", ""),
		UnreachableBorder: getColor("fg-dim", ""),
		WarningBg:     getColor("bg-warning", "bg-yellow-subtle"),
		WarningBorder: getColor("warning", "yellow"),
		
		// Players (for collaborative editing)
		Players: []PlayerColors{
			{
				Cursor:     getColor("accent-0", "green"),
				Background: getColor("accent-0", "green") + "3d", // Add transparency
				Selection:  getColor("accent-0", "green") + "20", // Light transparency
			},
			{
				Cursor:     getColor("accent-1", "yellow"),
				Background: getColor("accent-1", "yellow") + "3d",
				Selection:  getColor("accent-1", "yellow") + "20",
			},
			{
				Cursor:     getColor("accent-2", "cyan"),
				Background: getColor("accent-2", "cyan") + "3d",
				Selection:  getColor("accent-2", "cyan") + "20",
			},
			{
				Cursor:     getColor("accent-3", "magenta"),
				Background: getColor("accent-3", "magenta") + "3d",
				Selection:  getColor("accent-3", "magenta") + "20",
			},
		},
		
		// Syntax highlighting - optimized for ef-themes color system
		Syntax: ZedSyntax{
			Attribute:     ZedSyntaxStyle{Color: getColor("preprocessor", "magenta")},
			Boolean:       ZedSyntaxStyle{Color: getColor("constant", "green")},
			Comment:       ZedSyntaxStyle{Color: getColor("comment", "yellow-faint"), FontStyle: "italic"},
			CommentDoc:    ZedSyntaxStyle{Color: getColor("docstring", "green-faint"), FontStyle: "italic"},
			Constant:      ZedSyntaxStyle{Color: getColor("constant", "green-warmer")},
			Constructor:   ZedSyntaxStyle{Color: getColor("type", "green"), FontWeight: "bold"},
			Embedded:      ZedSyntaxStyle{Color: getColor("string", "red-warmer")},
			Emphasis:      ZedSyntaxStyle{FontStyle: "italic"},
			EmphasisStrong: ZedSyntaxStyle{FontWeight: "bold"},
			Enum:          ZedSyntaxStyle{Color: getColor("type", "green")},
			Function:      ZedSyntaxStyle{Color: getColor("fnname", "cyan-cooler"), FontWeight: "bold"},
			Hint:          ZedSyntaxStyle{Color: getColor("info", "blue-faint")},
			Keyword:       ZedSyntaxStyle{Color: getColor("keyword", "yellow"), FontWeight: "bold"},
			Label:         ZedSyntaxStyle{Color: getColor("keyword", "yellow-warmer")},
			LinkText:      ZedSyntaxStyle{Color: getColor("link", "blue")},
			LinkURI:       ZedSyntaxStyle{Color: getColor("link-alt", "cyan-cooler")},
			Number:        ZedSyntaxStyle{Color: getColor("constant", "green-warmer")},
			Operator:     ZedSyntaxStyle{Color: getColor("fg-main", ""), FontWeight: "bold"},  // Operators should stand out
			Predictive:    ZedSyntaxStyle{Color: addTransparency(getColor("fg-dim", ""), "60")},
			Preproc:       ZedSyntaxStyle{Color: getColor("preprocessor", "magenta")},
			Primary:       ZedSyntaxStyle{Color: getColor("fg-main", "")},
			Property:      ZedSyntaxStyle{Color: getColor("variable", "cyan-warmer")},
			Punctuation:   ZedSyntaxStyle{Color: getColor("fg-alt", "fg-main")},     // Subtle punctuation
			PunctuationBracket: ZedSyntaxStyle{Color: getColor("fg-alt", "fg-main")},
			PunctuationDelimiter: ZedSyntaxStyle{Color: getColor("fg-alt", "fg-main")},
			PunctuationListMarker: ZedSyntaxStyle{Color: getColor("fg-alt", "fg-main")},
			PunctuationSpecial: ZedSyntaxStyle{Color: getColor("keyword", "yellow")}, // Special punctuation stands out
			String:         ZedSyntaxStyle{Color: getColor("string", "red-warmer")},
			StringEscape:   ZedSyntaxStyle{Color: getColor("rx-escape", "green-cooler"), FontWeight: "bold"},
			StringRegex:    ZedSyntaxStyle{Color: getColor("rx-construct", "magenta-cooler")},
			StringSpecial:  ZedSyntaxStyle{Color: getColor("string", "red-cooler")},
			StringSpecialSymbol: ZedSyntaxStyle{Color: getColor("string", "red-cooler")},
			Tag:            ZedSyntaxStyle{Color: getColor("keyword", "yellow")},
			TextLiteral:    ZedSyntaxStyle{Color: getColor("string", "red-warmer")},
			Title:          ZedSyntaxStyle{Color: getColor("fg-intense", "fg-main"), FontWeight: "bold"},
			Type:           ZedSyntaxStyle{Color: getColor("type", "green")},
			TypeBuiltin:    ZedSyntaxStyle{Color: getColor("builtin", "red-cooler"), FontWeight: "bold"},
			Variable:       ZedSyntaxStyle{Color: getColor("variable", "cyan-warmer")},
			VariableBuiltin: ZedSyntaxStyle{Color: getColor("builtin", "red-cooler")},
			VariableParameter: ZedSyntaxStyle{Color: getColor("variable", "cyan-warmer"), FontStyle: "italic"},
			VariableSpecial: ZedSyntaxStyle{Color: getColor("variable", "cyan-cooler")},
			Variant:        ZedSyntaxStyle{Color: getColor("type", "green")},
		},
	}
}