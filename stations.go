package main

import (
	"bytes"
	"io"
	"os"
	"sort"
	"sync"
	"time"
)

// Station is everyone heard under one call.
type Station struct {
	Call    string    `json:"call"`
	Grid    string    `json:"grid"`
	Lat     float64   `json:"lat"`
	Lon     float64   `json:"lon"`
	HasLoc  bool      `json:"hasLoc"`
	Km      float64   `json:"km"`
	Bearing float64   `json:"bearing"`
	Country string    `json:"country"`
	CC      string    `json:"cc"` // ISO 3166 code, for the flag
	First   time.Time `json:"first"`
	Last    time.Time `json:"last"`
	Count   int       `json:"count"`
	BestSNR int       `json:"bestSnr"`
	Bands   []string  `json:"bands"`
	Modes   []string  `json:"modes"`
	// per band and mode, when last heard there (for filtering)
	Seen map[string]time.Time `json:"seen"`
}

// Log holds everything read from the WSJT-X files, and follows them as they grow.
type Log struct {
	mu       sync.Mutex
	stations map[string]*Station
	home     string // the listener's grid
	files    map[string]int64
}

func newLog(home string) *Log {
	return &Log{stations: map[string]*Station{}, home: home, files: map[string]int64{}}
}

func addTo(l []string, s string) []string {
	for _, x := range l {
		if x == s {
			return l
		}
	}
	l = append(l, s)
	sort.Strings(l)
	return l
}

func (lg *Log) add(d Decode) {
	s := lg.stations[d.Call]
	if s == nil {
		s = &Station{Call: d.Call, First: d.At, BestSNR: d.SNR, Bands: []string{}, Modes: []string{}, Seen: map[string]time.Time{}}
		s.Country, s.CC = lookupCountry(d.Call)
		lg.stations[d.Call] = s
	}
	s.Count++
	if d.At.Before(s.First) {
		s.First = d.At
	}
	if d.At.After(s.Last) {
		s.Last = d.At
	}
	if d.SNR > s.BestSNR {
		s.BestSNR = d.SNR
	}
	b := band(d.MHz)
	if b != "" {
		s.Bands = addTo(s.Bands, b)
	}
	s.Modes = addTo(s.Modes, d.Mode)
	if k := b + " " + d.Mode; d.At.After(s.Seen[k]) {
		s.Seen[k] = d.At
	}
	// keep the newest grid, but don't trade a 6-character one for its own 4-character square
	if d.Grid != "" && !(len(d.Grid) == 4 && len(s.Grid) == 6 && s.Grid[:4] == d.Grid) {
		s.setGrid(d.Grid, lg.home)
	}
}

func (s *Station) setGrid(g, home string) {
	lat, lon, ok := gridCentre(g)
	if !ok {
		return
	}
	s.Grid, s.Lat, s.Lon, s.HasLoc = g, lat, lon, true
	if hl, ho, ok := gridCentre(home); ok {
		s.Km, s.Bearing = distance(hl, ho, lat, lon)
	}
}

// SetHome changes the listener's grid and redoes the distances.
func (lg *Log) SetHome(g string) {
	lg.mu.Lock()
	defer lg.mu.Unlock()
	lg.home = g
	for _, s := range lg.stations {
		if s.Grid != "" {
			s.setGrid(s.Grid, g)
		}
	}
}

// Follow reads whatever has been added to a file since last time.
func (lg *Log) Follow(path string, parse func(io.Reader, func(Decode))) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	lg.mu.Lock()
	off := lg.files[path]
	lg.mu.Unlock()
	if st.Size() < off { // the file was cleared or replaced
		off = 0
	}
	if st.Size() == off {
		return nil
	}
	if _, err := f.Seek(off, io.SeekStart); err != nil {
		return err
	}
	b, err := io.ReadAll(io.LimitReader(f, st.Size()-off))
	if err != nil {
		return err
	}
	if i := bytes.LastIndexByte(b, '\n'); i >= 0 { // leave a half-written line for next time
		b = b[:i+1]
	} else {
		return nil
	}
	lg.mu.Lock()
	defer lg.mu.Unlock()
	parse(bytes.NewReader(b), lg.add)
	lg.files[path] = off + int64(len(b))
	return nil
}

// Stations returns a copy of everyone heard.
func (lg *Log) Stations() []Station {
	lg.mu.Lock()
	defer lg.mu.Unlock()
	out := make([]Station, 0, len(lg.stations))
	for _, s := range lg.stations {
		c := *s
		c.Bands, c.Modes = append([]string{}, s.Bands...), append([]string{}, s.Modes...)
		c.Seen = make(map[string]time.Time, len(s.Seen))
		for k, v := range s.Seen {
			c.Seen[k] = v
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Last.After(out[j].Last) })
	return out
}
