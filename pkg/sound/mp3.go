package sound

import (
	"fmt"
	"path/filepath"
	"strings"
	"github.com/google/uuid"
)

func newMP3(filePath string) *mp3 {
	return &mp3{
		filePath: filePath, 
		name: strings.Split(filepath.Base(filePath),".")[0],
		id: uuid.NewString(),
	}
}

type mp3 struct {
	filePath string
	name string
	id string
}

func (m *mp3) Play() {
	fmt.Println(m.filePath)
}

func (m *mp3) Name() string {
	return m.name
}

func (m *mp3) Id() string {
	return m.id
}