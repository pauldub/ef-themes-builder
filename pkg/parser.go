package pkg

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Parser handles parsing of ef-theme files using S-expressions
type Parser struct{}

// NewParser creates a new parser instance
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile parses an ef-theme file and returns a Theme struct
func (p *Parser) ParseFile(filename string) (*Theme, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filename, err)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filename, err)
	}

	sexpParser := NewSExpParser(string(content))
	expressions, err := sexpParser.Parse()
	if err != nil {
		return nil, fmt.Errorf("failed to parse S-expressions: %w", err)
	}

	theme := &Theme{
		Palette: make(map[string]string),
	}

	for _, expr := range expressions {
		if err := p.processExpression(expr, theme); err != nil {
			return nil, err
		}
	}

	if theme.Name == "" {
		return nil, fmt.Errorf("could not find theme name in %s", filename)
	}

	return theme, nil
}

func (p *Parser) parseDeftheme(list List, theme *Theme) error {
	if len(list.Elements) < 3 {
		return fmt.Errorf("deftheme must have at least name and description")
	}

	// Extract theme name
	if nameAtom, ok := list.Elements[1].(Atom); ok {
		theme.Name = nameAtom.Value
	}

	// Extract description
	if descAtom, ok := list.Elements[2].(Atom); ok && descAtom.Type == String {
		theme.Description = descAtom.Value
		
		// Determine if it's a light or dark theme based on description
		if strings.Contains(strings.ToLower(descAtom.Value), "light") {
			theme.Mode = "light"
		} else {
			theme.Mode = "dark"
		}
	}

	return nil
}

func (p *Parser) parseDefconst(list List, theme *Theme) error {
	if len(list.Elements) < 3 {
		return nil // Not a palette definition
	}

	// Check if this is a palette (name contains "palette")
	if nameAtom, ok := list.Elements[1].(Atom); ok {
		if !strings.Contains(nameAtom.Value, "palette") {
			return nil // Not a palette constant
		}
	}

	// The palette structure is: (defconst name ' (palette-list) doc)
	// So the palette is at index 3, with quote at index 2
	var paletteList List
	if len(list.Elements) > 3 {
		// Check if element 2 is a quote
		if quoteAtom, ok := list.Elements[2].(Atom); ok && quoteAtom.Value == "'" {
			// Element 3 should be the palette list
			if actualList, ok := list.Elements[3].(List); ok {
				paletteList = actualList
			}
		}
	}

	// Parse color definitions from the palette
	for _, elem := range paletteList.Elements {
		if colorList, ok := elem.(List); ok && len(colorList.Elements) == 2 {
			if nameAtom, ok := colorList.Elements[0].(Atom); ok {
				if valueAtom, ok := colorList.Elements[1].(Atom); ok {
					// Check if it's a hex color
					if strings.HasPrefix(valueAtom.Value, "#") && len(valueAtom.Value) == 7 {
						theme.Palette[nameAtom.Value] = valueAtom.Value
					}
				}
			}
		}
	}

	return nil
}

func (p *Parser) processExpression(expr SExp, theme *Theme) error {
	if list, ok := expr.(List); ok {
		if len(list.Elements) > 0 {
			if atom, ok := list.Elements[0].(Atom); ok {
				switch atom.Value {
				case "deftheme":
					return p.parseDeftheme(list, theme)
				case "defconst":
					return p.parseDefconst(list, theme)
				case "eval-and-compile":
					// Process all elements inside eval-and-compile
					for i := 1; i < len(list.Elements); i++ {
						if err := p.processExpression(list.Elements[i], theme); err != nil {
							return err
						}
					}
				}
			}
		}
	}
	return nil
}

// GetPaletteNames returns a sorted list of all color names in the palette
func (t *Theme) GetPaletteNames() []string {
	names := make([]string, 0, len(t.Palette))
	for name := range t.Palette {
		names = append(names, name)
	}
	return names
}