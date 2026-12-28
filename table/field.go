package table

// Field describes one input of a form.
type Field struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required,omitempty"`
	Hint     string `json:"hint,omitempty"`
	// Options are rows with a "value" and a "label".
	Options []Row `json:"options,omitempty"`
	// Default is what a new record starts with.
	Default any `json:"default,omitempty"`
}
