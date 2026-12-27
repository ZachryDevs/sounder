package sound

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

func newWav(filePath string) *wav {
	return &wav{
		filePath: filePath,
		name: strings.Split(filepath.Base(filePath),".")[0],
		id: uuid.NewString(),
	}
}


type wav struct {
	filePath string
	name string
	id string
}

func (w *wav) Play() {
	fmt.Println(w.filePath)
}

func (w *wav) Name() string {
	return w.name
}

func (w *wav) Id() string {
	return w.id
}