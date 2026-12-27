package sound

import (
	"fmt"
	"path/filepath"
	"strings"
)

func newMP3(filePath string) *mp3 {
	return &mp3{filePath: filePath, name: strings.Split(filepath.Base(filePath),".")[0]}
}

type mp3 struct {
	filePath string
	name string
}

func (m *mp3) Play() {
	fmt.Println(m.filePath)
}

func (m *mp3) Name() string {
	return m.name
}