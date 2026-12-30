package main

import (
	"encoding/json"
	"os"
	"time"
)

// StateEntry remembers per-URL probe history so stable streams rank higher across runs.
type StateEntry struct {
	OKStreak    int    `json:"ok_streak"`
	Fails       int    `json:"fails"`
	LastOK      string `json:"last_ok,omitempty"`
	LastLatency int    `json:"last_latency_ms,omitempty"`
	LastErr     string `json:"last_err,omitempty"`
}

type State struct {
	Updated string                `json:"updated"`
	Entries map[string]StateEntry `json:"entries"`
}

func loadState(path string, ttlHours int) *State {
	st := &State{Entries: map[string]StateEntry{}}
	b, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	_ = json.Unmarshal(b, st)
	if st.Entries == nil {
		st.Entries = map[string]StateEntry{}
	}
	cutoff := time.Now().Add(-time.Duration(ttlHours) * time.Hour)
	for k, e := range st.Entries {
		if e.LastOK != "" {
			if t, err := time.Parse(time.RFC3339, e.LastOK); err == nil && t.Before(cutoff) {
				delete(st.Entries, k)
			}
		}
	}
	return st
}

func (s *State) Record(url string, ok bool, latencyMs int, errMsg string, now time.Time) {
	e := s.Entries[url]
	if ok {
		e.OKStreak++
		e.Fails = 0
		e.LastOK = now.Format(time.RFC3339)
		e.LastLatency = latencyMs
		e.LastErr = ""
	} else {
		e.Fails++
		e.OKStreak /= 2
		e.LastErr = errMsg
	}
	s.Entries[url] = e
}

func (s *State) Save(path string, now time.Time) error {
	s.Updated = now.Format(time.RFC3339)
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
