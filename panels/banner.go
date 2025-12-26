package panels

import (
	"github.com/rivo/tview"
)

// BannerPanel represents the banner panel (Y in layout)
// Following Single Responsibility Principle - only handles banner display
type BannerPanel struct {
	*tview.TextView
}

// NewBannerPanel creates a new banner panel
func NewBannerPanel() *BannerPanel {
	textView := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	textView.SetBorder(false)

	// Banner text with styling
	banner := `[yellow::b]
╔═══════════════════════════════════════╗
║                                       ║
║      MONEY MANAGEMENT SYSTEM          ║
║                                       ║
╚═══════════════════════════════════════╝
[-::-]
[gray]Created by jusondac[-]
`
	textView.SetText(banner)

	return &BannerPanel{
		TextView: textView,
	}
}
