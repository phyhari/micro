package action

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/micro-editor/micro/v2/internal/buffer"
	"github.com/micro-editor/micro/v2/internal/clipboard"
	"github.com/micro-editor/micro/v2/internal/config"
	ulua "github.com/micro-editor/micro/v2/internal/lua"
	"github.com/micro-editor/micro/v2/internal/screen"
	"github.com/stretchr/testify/assert"
	lua "github.com/yuin/gopher-lua"
)

func newPaneWithCursors(t *testing.T, text string, ncursors int) *BufPane {
	ulua.L = lua.NewState()
	config.InitRuntimeFiles(false)
	config.InitGlobalSettings()
	config.GlobalSettings["backup"] = false
	config.GlobalSettings["fastdirty"] = true

	_, err := screen.InitMockScreen()
	assert.NoError(t, err)
	t.Cleanup(func() { screen.Screen.Fini() })
	InitGlobals()
	previousMethod := clipboard.CurrentMethod
	clipboard.SetMethod("internal")
	t.Cleanup(func() { clipboard.CurrentMethod = previousMethod })

	b := buffer.NewBufferFromString(text, "", buffer.BTDefault)
	h := NewBufPaneFromBuf(b, nil)
	h.Resize(80, 24)
	for y := 1; y < ncursors; y++ {
		b.AddCursor(buffer.NewCursor(b, buffer.Loc{X: 0, Y: y}))
	}
	assert.Equal(t, ncursors, b.NumCursors())
	return h
}

func TestPasteEventPastesAtEveryCursor(t *testing.T) {
	h := newPaneWithCursors(t, "a\nb\nc", 3)
	for i, part := range []string{"1", "2", "3"} {
		assert.NoError(t, clipboard.WriteMulti(part, clipboard.ClipboardReg, i, 3))
	}

	pasteAtAllCursors(h, "X")

	assert.Equal(t, "Xa\nXb\nXc", string(h.Buf.Bytes()))
}

func TestPasteEventUsesMultiClipboardPerCursor(t *testing.T) {
	h := newPaneWithCursors(t, "a\nb\nc", 3)

	// what Copy writes when 3 cursors each have a selection
	for i, s := range []string{"1", "2", "3"} {
		assert.NoError(t, clipboard.WriteMulti(s, clipboard.ClipboardReg, i, 3))
	}
	// The event carries the original copy even if the clipboard has changed.
	assert.NoError(t, clipboard.Write("different", clipboard.ClipboardReg))

	pasteAtAllCursors(h, "123")

	assert.Equal(t, "1a\n2b\n3c", string(h.Buf.Bytes()))
}

// pasteAtAllCursors feeds a tcell v3 bracketed paste: a start marker,
// one EventKey per grapheme cluster, and an end marker.
func pasteAtAllCursors(h *BufPane, text string) {
	h.HandleEvent(tcell.NewEventPaste(true))
	for _, r := range text {
		h.HandleEvent(tcell.NewEventKey(tcell.KeyRune, string(r), tcell.ModNone))
	}
	h.HandleEvent(tcell.NewEventPaste(false))
}
