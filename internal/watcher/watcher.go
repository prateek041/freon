package watcher

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/prateek041/freon/internal/provider"
)

type FSWatcher struct {
	w         *fsnotify.Watcher
	timers    map[string]*time.Timer
	providers []provider.Provider
}

func New(providers []provider.Provider) (*FSWatcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &FSWatcher{
		w:         w,
		timers:    make(map[string]*time.Timer),
		providers: providers,
	}, nil
}

func (fw *FSWatcher) Watch(ctx context.Context) error {
	for _, provider := range fw.providers {
		for _, dir := range provider.Dirs() {
			_, err := os.Stat(dir)
			if os.IsNotExist(err) {
				continue
			}
			if err := fw.w.Add(dir); err != nil {
				return fmt.Errorf("watcher: add %s: %w", dir, err)
			}
		}
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-fw.w.Events:
			if !ok {
				return nil
			}

			// skip any operation that is not Create or Write.
			if event.Op&(fsnotify.Write|fsnotify.Create) == 0 {
				continue
			}

			for _, p := range fw.providers {
				if p.Match(event.Name) {
					p.Parse()
				}
			}
		case _, ok := <-fw.w.Errors:
			if !ok {
				return nil
			}
		}
	}
}
