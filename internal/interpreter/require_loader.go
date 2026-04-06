package interpreter

import "sync"

type requireLoader struct {
	mu       sync.Mutex
	loaded   map[string]struct{}
	inFlight map[string]*requireLoad
}

type requireLoad struct {
	done chan struct{}
}

func newRequireLoader() *requireLoader {
	return &requireLoader{
		loaded:   make(map[string]struct{}),
		inFlight: make(map[string]*requireLoad),
	}
}

func (l *requireLoader) begin(path string) (wait <-chan struct{}, loaded bool, finish func(success bool)) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.loaded[path]; ok {
		return nil, true, nil
	}

	if load, ok := l.inFlight[path]; ok {
		return load.done, false, nil
	}

	load := &requireLoad{done: make(chan struct{})}
	l.inFlight[path] = load

	return nil, false, func(success bool) {
		l.mu.Lock()
		defer l.mu.Unlock()

		current, ok := l.inFlight[path]
		if !ok || current != load {
			return
		}

		delete(l.inFlight, path)
		if success {
			l.loaded[path] = struct{}{}
		}
		close(load.done)
	}
}
