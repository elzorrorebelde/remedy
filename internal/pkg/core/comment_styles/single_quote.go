package styles

// SingleQuote writes Visual Basic style line comments.
type SingleQuote struct {
}

// GetName returns the name the style is registered under.
func (SingleQuote) GetName() string {
	return "SingleQuote"
}

// GetOpeningString returns an empty string: this style has no block opening.
func (SingleQuote) GetOpeningString() string {
	return ""
}

// GetString returns the symbol prepended to every header line.
func (SingleQuote) GetString() string {
	return "' "
}

// GetClosingString returns an empty string: this style has no block closing.
func (SingleQuote) GetClosingString() string {
	return ""
}
