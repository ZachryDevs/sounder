package poller

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sounder/pkg/sound"
	"sync"
	"sync/atomic"
	"time"
)

var(
	Session *Poller
	once sync.Once
)

type Poller struct {
	maxUpperBound int
	pollIntervalSeconds int
	sounds        map[int]sound.Sound 
	globalCooldown int
	ctx context.Context
	cancel context.CancelFunc
	mu sync.RWMutex 
	running atomic.Bool
	done chan struct{}
}

// singleton
func NewPoller(sounds []sound.Sound, bound, pollInt, globalCooldown int, ctx context.Context) *Poller {
	once.Do(func() {
		soundMap := make(map[int]sound.Sound)
		for i, s := range sounds {
			soundMap[i] = s
		}

		Session = &Poller{
			maxUpperBound: bound,
			pollIntervalSeconds: pollInt,
			sounds: soundMap,
			ctx: ctx,
			globalCooldown: globalCooldown,
		}

	})
	return Session
}

func GetSession() (*Poller,error) {
	if Session == nil {
		return nil, errors.New("A session has not been created yet")
	}
	return Session, nil
}

func (p *Poller) Start() error {
	if p.running.Swap(true) {
		return errors.New("Poller already running")
	}

	ctx, cancel := context.WithCancel(p.ctx)
	done := make(chan struct{})

	p.mu.Lock()
	p.cancel = cancel
	p.done = done
	p.mu.Unlock()

	defer func() {
		cancel()
		p.running.Store(false)
		close(done)
	}()

	timer := time.NewTimer(time.Duration(p.pollIntervalSeconds)*time.Second)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()

	for {

		if err := ctx.Err(); err != nil {
			return err
		}

		p.mu.RLock()
		upperBound := p.maxUpperBound
		pollInterval := time.Duration(p.pollIntervalSeconds) * time.Second
		s, ok := p.sounds[rand.Intn(upperBound)]
		p.mu.RUnlock()

		if ok {
			s.Play()
			if !p.cooldown(ctx) {
				return ctx.Err()
			}
		} else {
			timer.Reset(pollInterval)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
	}

}

func (p *Poller) Stop() {
	p.mu.Lock()
	cancel := p.cancel
	done := p.done
	p.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

// TODO :: fix this garbage 
func (p *Poller) AddSound(s sound.Sound) {
	p.Stop()
	p.mu.Lock()
	p.sounds[len(p.sounds)] = s
	p.mu.Unlock()
	p.Start()
}

func (p *Poller) GetSounds() []sound.Sound {
	p.mu.Lock()
	defer p.mu.Unlock()
	soundSlice := make([]sound.Sound,0,len(p.sounds))
	for _, s := range p.sounds {
		soundSlice = append(soundSlice, s)
	}
	return soundSlice
}

func (p *Poller) cooldown(ctx context.Context) bool {

	if p.globalCooldown <= 0 {
		return true
	}

	fmt.Printf("Cooling down for %d seconds", p.globalCooldown)
	cycles := 5
	baseStep := p.globalCooldown / cycles 
	remainder := p.globalCooldown % cycles
	remaining := p.globalCooldown

	timer := time.NewTimer(0)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()

	for range cycles {
		fmt.Printf("%d seconds remaining\n", remaining)
		sleepDuration := baseStep

		if remainder > 0 {
			sleepDuration++
			remainder--
		}

		if sleepDuration == 0 {
			continue
		}

		timer.Reset(time.Duration(sleepDuration) * time.Second)

		select {
		case <-ctx.Done():
			fmt.Println("Cooldown cancelled!")
			return false
		case <-timer.C:
			remaining -= sleepDuration
		}
	}

	fmt.Println("Done cooling down!")
	return true
}
