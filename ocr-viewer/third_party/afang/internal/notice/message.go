// Package notice identifies complete messages written for the tray and Photoshop panel.
package notice

import "errors"

// Message retains the punctuation and casing used by the panel's translation keys.
type Message string

func (m Message) Error() string { return string(m) }

// Text keeps secondary errors (for example a failed cleanup) out of a translated
// message. Callers can still inspect the original error chain for diagnostics.
func Text(err error) string {
	if msg, ok := errors.AsType[Message](err); ok {
		return string(msg)
	}
	return err.Error()
}
