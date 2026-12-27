package sound

import (
	"errors"
	"path/filepath"
	"strings"
)

type Sound interface {
	Play()
	Name() string
	Id() string
}


func NewSound(fullFilePath string) (Sound, error) {

	fileName := strings.Split(filepath.Base(fullFilePath),".")
	if len(fileName) < 2 {
		return nil, errors.New("Invalid filepath")
	}
	extension := fileName[len(fileName)-1]

	switch extension{
	case "mp3":
		return newMP3(fullFilePath),nil
	case "wav":
		return newWav(fullFilePath), nil
	default:
		return nil, errors.New("unsupported filetype: "+extension)
	}
}