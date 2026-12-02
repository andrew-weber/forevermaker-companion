package desktop

import (
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func statusSegments(account Account, origin string) []widget.RichTextSegment {
	if !account.SignedIn || account.Name == "" {
		return []widget.RichTextSegment{bodyText(account.Line(), false)}
	}

	page, err := accountPage(origin, account.Name)
	if err != nil {
		return []widget.RichTextSegment{bodyText(account.Line(), false)}
	}

	return []widget.RichTextSegment{
		bodyText("You are signed in as ", true),
		&nameLink{Text: account.Name, URL: page},
		bodyText(".", true),
	}
}

func accountPage(origin, name string) (*url.URL, error) {
	base := strings.TrimRight(strings.TrimSpace(origin), "/")
	return url.Parse(base + "/profile/@" + url.PathEscape(name))
}

func bodyText(text string, inline bool) *widget.TextSegment {
	return &widget.TextSegment{
		Text: text,
		Style: widget.RichTextStyle{
			ColorName: theme.ColorNameForeground,
			SizeName:  theme.SizeNameText,
			Inline:    inline,
		},
	}
}

// nameLink is the signed-in account name. It is bold and opens that public profile.
type nameLink struct {
	Text string
	URL  *url.URL
}

func (n *nameLink) Inline() bool {
	return true
}

func (n *nameLink) Textual() string {
	return n.Text
}

func (n *nameLink) Visual() fyne.CanvasObject {
	return n.box(widget.NewHyperlinkWithStyle(n.Text, n.URL, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
}

func (n *nameLink) Update(object fyne.CanvasObject) {
	link := object.(*fyne.Container).Objects[0].(*widget.Hyperlink)
	link.Text = n.Text
	link.URL = n.URL
	link.Alignment = fyne.TextAlignLeading
	link.TextStyle = fyne.TextStyle{Bold: true}
	link.Refresh()
}

func (n *nameLink) Select(fyne.Position, fyne.Position) {}

func (n *nameLink) SelectedText() string {
	return ""
}

func (n *nameLink) Unselect() {}

func (n *nameLink) box(link *widget.Hyperlink) fyne.CanvasObject {
	return container.New(&textUnpad{parent: link}, link)
}

type textUnpad struct {
	parent fyne.Widget
}

func (u *textUnpad) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	pad := theme.SizeForWidget(theme.SizeNameInnerPadding, u.parent) * -1
	objects[0].Move(fyne.NewPos(pad, pad))
	objects[0].Resize(size.Add(fyne.NewSize(pad*-2, pad*-2)))
}

func (u *textUnpad) MinSize(objects []fyne.CanvasObject) fyne.Size {
	pad := theme.SizeForWidget(theme.SizeNameInnerPadding, u.parent) * 2
	return objects[0].MinSize().Subtract(fyne.NewSize(pad, pad))
}

var _ widget.RichTextSegment = (*nameLink)(nil)
