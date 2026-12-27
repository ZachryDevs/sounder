package sound

import (
	"fmt"
	"path/filepath"
	"strings"
)

func newWav(filePath string) *wav {
	return &wav{filePath: filePath, name: strings.Split(filepath.Base(filePath),".")[0]}
}


type wav struct {
	filePath string
	name string
}

func (w *wav) Play() {
	fmt.Println(w.filePath)
}

func (w *wav) Name() string {
	return w.name
}