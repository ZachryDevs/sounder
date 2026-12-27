package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sounder/pkg/poller"
	"sounder/pkg/sound"
	"syscall"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sheep, err := sound.NewSound("foo/bar/sheep.wav")
	if err != nil {
		panic(err.Error())
	}
	murloc, err := sound.NewSound("foo/bar/murloc.mp3")
	if err != nil {
		panic(err.Error())
	}
	sounds := []sound.Sound{sheep,murloc}
	svc := poller.NewPoller(sounds,300,1,180,ctx)
	
	go svc.Start()
	<-ctx.Done()
	fmt.Println("shutting down...")
	stop()
	svc.Stop()
	fmt.Println("Cleanup done")
}