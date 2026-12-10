package uv

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRendererPartialScrollRestoresTerminalMargins(t *testing.T) {
	for _, delta := range []int{1, -1} {
		t.Run(fmt.Sprintf("delta=%d", delta), func(t *testing.T) {
			r, screen, out := hardScrollFixture(t)
			// The terminal can grow before this frame is displayed.
			if !r.scrolln(screen, delta, 2, 5, screen.Height()-1) {
				t.Fatal("partial hardware scroll was skipped")
			}
			if err := r.Flush(); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); !strings.HasPrefix(got, ansi.SetTopBottomMargins(3, 6)) ||
				!strings.HasSuffix(got, ansi.SetTopBottomMargins(0, 0)) {
				t.Fatalf("partial scroll must restore the default margins: %q", got)
			}
		})
	}
}

func TestRendererAvoidsExposingRowsInTheWrongBackground(t *testing.T) {
	for _, delta := range []int{-2, 2} {
		for _, style := range []struct {
			name string
			cell Style
		}{
			{name: "background", cell: Style{Bg: ansi.Blue}},
			{name: "reverse", cell: Style{Attrs: AttrReverse}},
		} {
			t.Run(fmt.Sprintf("delta=%d/%s", delta, style.name), func(t *testing.T) {
				r, screen, out := hardScrollFixture(t)
				const top, bottom = 2, 5
				y := top // First newly exposed row when scrolling down.
				if delta > 0 {
					y = bottom // Last newly exposed row when scrolling up.
				}
				x := screen.Width() - 1
				cell := EmptyCell
				cell.Style = style.cell
				screen.SetCell(x, y, &cell)
				if r.scrolln(screen, delta, top, bottom, screen.Height()-1) || r.Buffered() != 0 {
					t.Fatal("hardware scroll would expose a default-background strip")
				}

				// A colored cell outside the exposed rows shouldn't disable
				// hardware scrolling. Start with a styled pen to check its reset.
				screen.SetCell(x, y, &EmptyCell)
				screen.SetCell(x, 0, &cell)
				r.updatePen(&cell)
				if err := r.Flush(); err != nil {
					t.Fatal(err)
				}
				out.Reset()
				if !r.scrolln(screen, delta, top, bottom, screen.Height()-1) {
					t.Fatal("default-background hardware scroll was skipped")
				}
				if !r.cur.Style.IsZero() {
					t.Fatal("hardware scroll didn't restore the default pen")
				}
			})
		}
	}
}

func hardScrollFixture(t *testing.T) (*TerminalRenderer, *RenderBuffer, *bytes.Buffer) {
	t.Helper()
	const width, height = 12, 8
	var out bytes.Buffer
	r := NewTerminalRenderer(&out, []string{"TERM=xterm-256color"})
	r.SetFullscreen(true)
	r.Resize(width, height)
	screen := NewRenderBuffer(width, height)
	screen.SetCell(0, 0, &Cell{Content: "A", Width: 1})
	r.Render(screen)
	if err := r.Flush(); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	return r, screen, &out
}
