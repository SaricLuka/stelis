package clipboard

import "errors"

// Browser paste events enter the terminal through xterm.js. Never request
// system clipboard access from a background Bubble Tea command.
func init() { Unsupported = true }

func readAll() (string, error) { return "", errors.New("paste through the browser") }
func writeAll(string) error    { return errors.New("copy through the browser") }
