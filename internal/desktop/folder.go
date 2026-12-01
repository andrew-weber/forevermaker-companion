package desktop

import (
	"errors"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

func (v *view) chooseFolderFallback() {
	dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			v.setNotice(err.Error())
			return
		}

		if uri == nil {
			return
		}

		v.useFolder(uri.Path(), nil)
	}, v.window)
}

func folderPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	if parsed.Scheme == "file" {
		return parsed.Path, nil
	}

	if parsed.Scheme == "" {
		return raw, nil
	}

	return "", errFolderElsewhere
}

var errFolderElsewhere = errors.New("that folder is not on this computer")
