//go:build linux

package desktop

import (
	"fyne.io/fyne/v2"

	"github.com/rymdport/portal/filechooser"
)

func (v *view) chooseFolder() {
	go func() {
		uris, err := filechooser.OpenFile("", "Choose folder", &filechooser.OpenFileOptions{
			Directory: true,
		})
		if err != nil {
			fyne.Do(v.chooseFolderFallback)
			return
		}

		path := ""
		var pathErr error
		if len(uris) > 0 {
			path, pathErr = folderPath(uris[0])
		}

		fyne.Do(func() {
			if pathErr != nil {
				v.setNotice(pathErr.Error())
				return
			}

			v.useFolder(path, nil)
		})
	}()
}
