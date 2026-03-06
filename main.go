package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

type Watcher interface {
	Watch(onChange func())
}

type FWatcher struct {
	dirs   []string
	timers map[string]*time.Timer
}

func NewWatcher(dirs []string) FWatcher {
	return FWatcher{
		dirs,
		make(map[string]*time.Timer),
	}
}

func (fw *FWatcher) Watch(ctx context.Context, onChange func()) error {
	fileWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	defer fileWatcher.Close()

	// Loop over provided paths and add them to the watcher.
	for _, dir := range fw.dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		if err := fileWatcher.Add(dir); err != nil {
			return err
		}
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-fileWatcher.Events:
			if !ok {
				return nil
			}

			if event.Op&(fsnotify.Write|fsnotify.Create) == 0 {
				continue
			}

			fmt.Println("File Changed, and you should watch it.", event.Name)
		}
	}
}

func main() {
	fmt.Println("This is going to run")
	dirsToWatch := []string{"/Users/prateek/Desktop/dev/personal/learnings/freon"}
	watcher := NewWatcher(dirsToWatch)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)

	go func() {
		errCh <- watcher.Watch(ctx, func() {
			fmt.Println("Something in the file was changed")
		})
	}()
	<-ctx.Done()
	fmt.Println("shutting down")
}
