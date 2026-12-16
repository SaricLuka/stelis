package tea

// xterm.js is a byte stream, with no raw TTY state or OS job control.
// The browser's ResizeObserver sends WindowSizeMsg directly.
const suspendSupported = false

func suspendProcess()                               {}
func (*Program) initInput() error                   { return nil }
func (*Program) listenForResize(done chan struct{}) { close(done) }
