package main

import (
	"context"
	"io"
	"syscall/js"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/SaricLuka/stelis/tui"
)

type browserTerminal struct{}

func (browserTerminal) Write(data []byte) (int, error) {
	// Preserve UTF-8 characters split across writes. xterm decodes the byte stream.
	buf := js.Global().Get("Uint8Array").New(len(data))
	n := js.CopyBytesToJS(buf, data)
	js.Global().Call("postMessage", buf)
	return n, nil
}

func savePreferences(preferences string) error {
	js.Global().Call("postMessage", map[string]any{"preferences": preferences})
	return nil
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	initial := js.Global().Get("initial")
	input, writer := io.Pipe()
	defer input.Close()
	program := tui.NewSession(ctx, initial.Get("preferences").String(), savePreferences,
		tea.WithInput(input), tea.WithOutput(browserTerminal{}),
		tea.WithWindowSize(initial.Get("cols").Int(), initial.Get("rows").Int()),
		tea.WithEnvironment([]string{"TERM=xterm-256color"}),
		tea.WithColorProfile(colorprofile.TrueColor), tea.WithoutSignalHandler())
	onMessage := js.FuncOf(func(_ js.Value, args []js.Value) any {
		data := args[0].Get("data")
		if data.Type() == js.TypeString {
			_, _ = io.WriteString(writer, data.String())
		} else {
			program.Send(tea.WindowSizeMsg{Width: data.Get("cols").Int(), Height: data.Get("rows").Int()})
		}
		return nil
	})
	defer onMessage.Release()
	js.Global().Set("onmessage", onMessage)
	js.Global().Call("postMessage", map[string]any{"ready": true})
	if _, err := program.Run(); err != nil {
		js.Global().Get("console").Call("error", err.Error())
		js.Global().Set("failed", true)
	}
}
