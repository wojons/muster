package config

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
	"github.com/wojons/muster/pkg/log"
)

// Watcher enables hot-reloading of configuration files using fsnotify.
// It watches for changes to the configuration file and triggers callbacks
// when changes are detected.
type Watcher struct {
	v        *viper.Viper
	onChange func()
	stopCh   chan struct{}
	mu       sync.RWMutex
	configMu sync.RWMutex
	watching bool
	watcher  *fsnotify.Watcher
	done     chan struct{}
}

// NewWatcher creates a new configuration watcher for the given viper instance.
// The onChange callback is invoked whenever the configuration file changes.
func NewWatcher(v *viper.Viper, onChange func()) *Watcher {
	return &Watcher{
		v:        v,
		onChange: onChange,
		stopCh:   make(chan struct{}),
	}
}

// WatchConfig starts watching the configuration file for changes.
// This method is safe to call multiple times - subsequent calls are no-ops
// if already watching.
func (w *Watcher) WatchConfig() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.watching {
		return nil
	}
	path := w.v.ConfigFileUsed()
	if path == "" {
		return fmt.Errorf("cannot watch config: no config file has been read")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve config path: %w", err)
	}
	f, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create config watcher: %w", err)
	}
	if err := f.Add(filepath.Dir(path)); err != nil {
		_ = f.Close()
		return fmt.Errorf("watch config directory: %w", err)
	}
	done := make(chan struct{})
	w.watcher, w.done, w.watching = f, done, true
	go w.watch(f, done, path)
	return nil
}

func (w *Watcher) watch(f *fsnotify.Watcher, done chan struct{}, path string) {
	defer close(done)
	defer func() { _ = f.Close() }()
	for {
		select {
		case e, ok := <-f.Events:
			if !ok {
				return
			}
			if filepath.Clean(e.Name) != path || e.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename|fsnotify.Remove) == 0 {
				continue
			}
			w.configMu.Lock()
			err := w.v.ReadInConfig()
			w.configMu.Unlock()
			if err != nil {
				log.Global().Error().Err(err).Str("file", e.Name).Msg("Failed to reload config")
			}
			log.Global().Info().Str("file", e.Name).Msg("Config file changed")
			if w.onChange != nil {
				w.onChange()
			}
		case err, ok := <-f.Errors:
			if !ok {
				return
			}
			log.Global().Error().Err(err).Msg("Config watcher error")
		}
	}
}

// Stop stops watching for configuration changes.
// This method is safe to call multiple times.
func (w *Watcher) Stop() {
	w.mu.Lock()
	if !w.watching {
		w.mu.Unlock()
		return
	}

	select {
	case <-w.stopCh:
		// Already closed
	default:
		close(w.stopCh)
	}

	f, done := w.watcher, w.done
	w.watching = false
	w.watcher, w.done = nil, nil
	w.mu.Unlock()
	if f != nil {
		_ = f.Close()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(time.Second):
			// A callback that calls Stop synchronously cannot let the watch
			// goroutine finish; do not hang the caller waiting for it.
			log.Global().Warn().Msg("config watcher did not stop within 1s")
		}
	}
}

// IsWatching returns true if the watcher is currently active.
func (w *Watcher) IsWatching() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.watching
}

// GetConfig retrieves the current configuration as a typed Config struct.
// This unmarshals the viper configuration into the Config type.
func (w *Watcher) GetConfig() (*Config, error) {
	w.configMu.RLock()
	defer w.configMu.RUnlock()
	var cfg Config
	if err := w.v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}
	return &cfg, nil
}
