package lsp

type CodeActionRequest struct {
	Request
	Params CodeActionParams `json:"params"`
}

type CodeActionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Range        Range                  `json:"range"`
	Context      CodeActionContext      `json:"context"`
}

type CodeActionContext struct {
	Diagnostics []Diagnostic `json:"diagnostics"`
}

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

type CodeActionResponse struct {
	Response
	Result []CodeAction `json:"result"`
}

type CodeActionKind string

const (
	QuickFix CodeActionKind = "quickfix"
	Refactor CodeActionKind = "refactor"
	Censor   CodeActionKind = "censor"
	Replace  CodeActionKind = "replace"
)

type CodeAction struct {
	Title string `json:"title"`

	Kind *CodeActionKind `json:"kind"`

	Diagnostics *[]Diagnostic `json:"diagnostics"`

	/**
	 * The workspace edit this code action performs.
	 */
	Edit *WorkspaceEdit `json:"edit"`
}

type WorkspaceEdit struct {
	Changes         *map[DocumentURI][]TextEdit `json:"changes"`
	DocumentChanges *[]TextDocumentEdit         `json:"documentChanges"`
}
type DocumentURI string

type TextDocumentEdit struct {
	/**
	 * The text document to change.
	 */
	TextDocument OptionalVersionedTextDocumentIdentifier `json:"textDocument"`

	/**
	 * The edits to be applied.
	 *
	 * @since 3.16.0 - support for AnnotatedTextEdit. This is guarded by the
	 * client capability `workspace.workspaceEdit.changeAnnotationSupport`
	 */
	Edits TextEdit `json:"edits"`
}

type OptionalVersionedTextDocumentIdentifier struct {
	Version *int `json:"version"`
}
type TextEdit struct {
	/**
	 * The range of the text document to be manipulated. To insert
	 * text into a document create a range where start === end.
	 */
	Range Range `json:"range"`

	/**
	 * The string to be inserted. For delete operations use an
	 * empty string.
	 */
	NewText string `json:"newText"`
}

type Command struct {
	/**
	 * Title of the command, like `save`.
	 */
	Title string `json:"title"`
	/**
	 * The identifier of the actual command handler.
	 */
	Command string `json:"command"`
	/**
	 * Arguments that the command handler should be
	 * invoked with.
	 */
	Arguments *[]any `json:"arguments"`
}
