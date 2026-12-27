package main

import (
	"context"
	"sounder/pkg/poller"
	"sounder/pkg/sound"
)

func main() {
	sheep, err := sound.NewSound("foo/bar/sheep.wav")
	if err != nil {
		panic(err.Error())
	}
	murloc, err := sound.NewSound("foo/bar/murloc.mp3")
	if err != nil {
		panic(err.Error())
	}
	sounds := []sound.Sound{sheep,murloc}
	svc := poller.NewPoller(sounds,300,1,180,context.Background())
	err = svc.Start()
	if err != nil {
		panic(err.Error())
	}
}