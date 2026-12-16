package config

import (
	"os"
	"time"
)

// Live is a configuration that follows its file while the program runs.
type Live struct {
	path, home string
	zone       *time.Location
	good       Config
	changed    time.Time
	size       int64
}

// Follow starts with a configuration that was already loaded from this file.
func Follow(path, home string, zone *time.Location, current Config) *Live {
	live := &Live{path: path, home: home, zone: zone, good: current}
	live.changed, live.size = stamp(path)
	return live
}

// Refresh returns the current settings and whether the file has changed since the last call. If it has a mistake, it
// returns the last good settings with the mistake. It's cheap enough to call every second.
func (l *Live) Refresh() (Config, bool, error) {
	changed, size := stamp(l.path)
	if changed.Equal(l.changed) && size == l.size {
		return l.good, false, nil
	}
	l.changed, l.size = changed, size
	config, err := Load(l.path, l.home, l.zone)
	if err != nil {
		return l.good, true, err
	}
	l.good = config
	return config, true, nil
}

func stamp(path string) (time.Time, int64) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, 0
	}
	return info.ModTime(), info.Size()
}
