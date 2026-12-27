package main

import "fmt"

// Text is one message in both interface languages.
type Text struct {
	En string `json:"en"`
	Fa string `json:"fa"`
}

func textf(en, fa string, a ...any) Text {
	return Text{fmt.Sprintf(en, a...), fmt.Sprintf(fa, a...)}
}

// Error lets a Text be returned as an error and shown in either language.
func (t Text) Error() string { return t.En }
