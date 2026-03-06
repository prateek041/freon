package main

import (
	"fmt"

	"github.com/prateek041/freon/internal/provider"
	"github.com/prateek041/freon/internal/provider/claudecode"
	localdev "github.com/prateek041/freon/internal/provider/localDev"
	"github.com/prateek041/freon/internal/watcher"
)

func main() {
	providers := []provider.Provider{
		claudecode.New(),
		localdev.New(),
	}
	fsWatcher, err := watcher.New(providers); err != nil{
		fmt.Errorf("Error starting the watcher %v", err)
	}
}
