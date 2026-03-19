package analysis

import (
	"fmt"
	"strings"

	"github.com/2uan2/educationalsp/lsp"
)

type State struct {
	Documents map[string]string
}

func NewState() State {
	return State{Documents: map[string]string{}}
}

func (s *State) OpenDocument(uri, text string) []lsp.Diagnostic {
	s.Documents[uri] = text
	return getDiagnosticForFile(text)
}

func getDiagnosticForFile(text string) []lsp.Diagnostic {
	diagnostics := []lsp.Diagnostic{}
	for row, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "Vs Code") {
			idx := strings.Index(line, "Vs Code")
			diagnostics = append(diagnostics, lsp.Diagnostic{
				Range: lsp.Range{
					Start: lsp.Position{row, idx},
					End:   lsp.Position{row, idx + len("Vs Code")},
				},
				Severity: 1,
				Source:   "Common Sense",
				Message:  "Please no cussing",
			})
		}

	}
	return diagnostics
}

func (s *State) UpdateDocument(uri, text string) []lsp.Diagnostic {
	s.Documents[uri] = text
	return getDiagnosticForFile(text)
}

func (s *State) Hover(id int, uri string, position lsp.Position) lsp.HoverResponse {
	document := s.Documents[uri]
	documentLength := len(document)
	return lsp.HoverResponse{
		Response: lsp.Response{
			RPC: "2.0",
			ID:  &id,
		},
		Result: lsp.HoverResult{
			Contents: fmt.Sprintf("Hello, from LSP, your document is %d characters long", documentLength),
		},
	}
}

func (s *State) CodeActions(id int, uri string, position lsp.Position) lsp.CodeActionResponse {
	document := s.Documents[uri]
	lines := strings.Split(document, "\n")
	wordCount := 0

	censor := lsp.Censor
	replace := lsp.Replace
	actions := make([]lsp.CodeAction, 0)

	wordUnderCursorStart := 0
	wordUnderCursorEnd := 0
	for i, c := range lines[position.Line][:position.Character] {
		if c == ' ' {
			wordCount++
			wordUnderCursorStart = i
		}
	}
	words := strings.Split(lines[position.Line], " ")

	wordUnderCursor := words[wordCount]
	wordUnderCursorEnd = wordUnderCursorStart + len(wordUnderCursor) + 1
	wordUnderCursorStart += 1
	if wordUnderCursor == "VsCode" {
		censorChanges := make(map[lsp.DocumentURI][]lsp.TextEdit)
		censorTextEdits := make([]lsp.TextEdit, 0)
		censorTextEdits = append(censorTextEdits,
			lsp.TextEdit{
				Range: lsp.Range{
					Start: lsp.Position{position.Line, wordUnderCursorStart},
					End:   lsp.Position{position.Line, wordUnderCursorEnd},
				},
				NewText: "VsC*de",
			},
		)
		censorChanges[lsp.DocumentURI(uri)] = censorTextEdits
		actions = append(actions, lsp.CodeAction{
			Title: "Censor",
			Kind:  &censor,
			Edit: &lsp.WorkspaceEdit{
				Changes: &censorChanges,
			},
		})

		replaceChanges := make(map[lsp.DocumentURI][]lsp.TextEdit)
		replaceTextEdits := make([]lsp.TextEdit, 0)
		replaceTextEdits = append(replaceTextEdits,
			lsp.TextEdit{
				Range: lsp.Range{
					Start: lsp.Position{position.Line, wordUnderCursorStart},
					End:   lsp.Position{position.Line, wordUnderCursorEnd},
				},
				NewText: "Neovim",
			},
		)
		replaceChanges[lsp.DocumentURI(uri)] = replaceTextEdits
		actions = append(actions, lsp.CodeAction{
			Title: "Replace with superior editor",
			Kind:  &replace,
			Edit: &lsp.WorkspaceEdit{
				Changes: &replaceChanges,
			},
		})
	}
	return lsp.CodeActionResponse{
		Response: lsp.Response{
			RPC: "2.0",
			ID:  &id,
		},
		Result: actions,
	}
}

func (s *State) Completion(id int, uri string, position lsp.Position) lsp.CompletionResponse {

	completions := make([]lsp.CompletionItem, 0)
	completions = append(completions, lsp.CompletionItem{
		Label:         "Neovim",
		Detail:        "Very cool editor",
		Documentation: "Better than VsC*ode",
	})
	completions = append(completions, lsp.CompletionItem{
		Label:         "VsC*de",
		Detail:        "Very ass editor",
		Documentation: "Worse than Neovim",
	})
	return lsp.CompletionResponse{
		Response: lsp.Response{
			RPC: "2.0",
			ID:  &id,
		},
		Result: completions,
	}
}

func (s *State) Definition(id int, uri string, position lsp.Position) lsp.DefinitionResponse {
	return lsp.DefinitionResponse{
		Response: lsp.Response{
			RPC: "2.0",
			ID:  &id,
		},
		Result: lsp.Location{
			URI: uri,
			Range: lsp.Range{
				Start: lsp.Position{
					Line:      position.Line - 1,
					Character: 0,
				},
				End: lsp.Position{
					Line:      position.Line - 1,
					Character: 0,
				},
			},
		},
	}
}
