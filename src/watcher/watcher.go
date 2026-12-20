// wrapper for fsnotify library

package watcher

import (
	"gotaway/src/config"

	"github.com/fsnotify/fsnotify"
)

// gorutine function for watching events
//go:inline
func manageFileWatcher(watcher *fsnotify.Watcher, events chan string) {
  for {
  	select {
    	case event, ok := <-watcher.Events:
      	if !ok {
        	return
        }

        if event.Has(fsnotify.Write) {
        	events <- event.Name
        }

      case err, ok := <-watcher.Errors:
				if !ok || err != nil {
       	 	return
      	}
    }
  }
}

func InitializeFileWatcher(events chan string) (err error) {
	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		return
	}

	defer watcher.Close()

	err = watcher.Add(config.ConfigurationFilename)

	if err != nil {
		return
	}

	manageFileWatcher(watcher, events)

	return
}