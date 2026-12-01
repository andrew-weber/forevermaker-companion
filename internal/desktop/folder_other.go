//go:build !linux

package desktop

func (v *view) chooseFolder() {
	v.chooseFolderFallback()
}
