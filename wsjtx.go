package main

// Reading WSJT-X's own decode logs: ALL.TXT (FT8, FT4 and the other JT modes)
// and ALL_WSPR.TXT. HeardMap only reads these files; it never writes to them.

import (
	"bufio"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Decode is one station heard once.
type Decode struct {
	At   time.Time
	MHz  float64
	Mode string
	SNR  int
	Call string
	Grid string // "" when this message had none
}

var (
	reCall = regexp.MustCompile(`^([A-Z0-9]{1,4}/)?([A-Z0-9]{0,2}[0-9][A-Z0-9]{0,3}[A-Z])(/[A-Z0-9]{1,4})?$`)
	reGrid = regexp.MustCompile(`^[A-R]{2}[0-9]{2}([A-X]{2})?$`)
	// CQ modifiers: CQ DX, CQ POTA, CQ NA, CQ 123 ...
	reMod = regexp.MustCompile(`^([A-Z]{1,4}|[0-9]{3})$`)
)

// isCall: looks like a callsign. Prefixes never start with 0 or Q, and only
// 1A (Sovereign Military Order of Malta) starts with 1, so balloon telemetry
// such as 0Q1ABC or 1X2... is left out.
func isCall(s string) bool {
	if !reCall.MatchString(s) || !strings.ContainsAny(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		return false
	}

	switch s[0] {
	case '0', 'Q':
		return false
	case '1':
		return strings.HasPrefix(s, "1A")
	}
	return true
}

func isGrid(s string) bool { return reGrid.MatchString(s) && s != "RR73" }

// sender finds who sent a standard FT8/FT4 message, and their grid if given.
//
//	CQ K1ABC FN42          CQ POTA K1ABC FN42     K1ABC W9XYZ EN52
//	K1ABC W9XYZ -12        K1ABC W9XYZ RR73       <K1ABC> W9XYZ R-05
func sender(msg string) (call, grid string) {
	f := strings.Fields(msg)
	for i := range f {
		f[i] = strings.Trim(f[i], "<>")
	}
	if len(f) < 2 || strings.Contains(msg, ";") { // fox/hound multi-stream messages: skip
		return "", ""
	}
	var i int
	if f[0] == "CQ" || f[0] == "QRZ" || f[0] == "DE" {
		i = 1
		if len(f) > 2 && reMod.MatchString(f[1]) && !isCall(f[1]) {
			i = 2
		}
	} else {
		if !isCall(f[0]) && f[0] != "..." {
			return "", ""
		}
		i = 1
	}
	if i >= len(f) || !isCall(f[i]) {
		return "", ""
	}
	call = f[i]
	if i+1 < len(f) && isGrid(f[i+1]) {
		grid = f[i+1]
	}
	return call, grid
}

// parseAll reads ALL.TXT lines such as
//
//	261222_195030    14.074 Rx FT8    -12  0.2  704 CQ N5LOW EL29
func parseAll(r io.Reader, fn func(Decode)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 8 || f[2] != "Rx" {
			continue
		}
		at, err := time.Parse("060102_150405", f[0])
		if err != nil {
			continue
		}
		mhz, err1 := strconv.ParseFloat(f[1], 64)
		snr, err2 := strconv.Atoi(f[4])
		if err1 != nil || err2 != nil {
			continue
		}
		call, grid := sender(strings.Join(f[7:], " "))
		if call == "" {
			continue
		}
		fn(Decode{at, mhz, f[3], snr, call, grid})
	}
}

// parseWSPR reads ALL_WSPR.TXT lines such as
//
//	261222 2010 -28 -0.06  14.0971598  KE6VNI EN72 23  ...
func parseWSPR(r io.Reader, fn func(Decode)) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 8 {
			continue
		}
		at, err := time.Parse("060102 1504", f[0]+" "+f[1])
		if err != nil {
			continue
		}
		snr, err1 := strconv.Atoi(f[2])
		mhz, err2 := strconv.ParseFloat(f[4], 64)
		if err1 != nil || err2 != nil {
			continue
		}
		call, grid := strings.Trim(f[5], "<>"), f[6]
		if !isCall(call) {
			continue // telemetry from balloons and other odd beacons
		}
		if !isGrid(grid) {
			grid = ""
		}
		fn(Decode{at, mhz, "WSPR", snr, call, grid})
	}
}

// wsjtxDir is where WSJT-X keeps ALL.TXT on this system.
func wsjtxDir() string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "WSJT-X")
	case "windows":
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "WSJT-X")
	}
	return filepath.Join(home, ".local", "share", "WSJT-X")
}

// wsjtxFolders lists WSJT-X's data folders under parent. WSJT-X started with
// --rig-name=NAME keeps its files in "WSJT-X - NAME" beside the usual
// "WSJT-X", so every such folder is read.
func wsjtxFolders(parent string) []string {
	m, _ := filepath.Glob(filepath.Join(parent, "WSJT-X*"))
	var out []string
	for _, d := range m {
		name := filepath.Base(d)
		if name != "WSJT-X" && !strings.HasPrefix(name, "WSJT-X - ") {
			continue
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			out = append(out, d)
		}
	}
	return out // Glob sorts, so plain "WSJT-X" comes first
}

// wsjtxGrid reads MyGrid from WSJT-X's settings, trying the plain
// WSJT-X.ini first and then those of any --rig-name copies.
func wsjtxGrid() string {
	home, _ := os.UserHomeDir()
	var inis []string
	switch runtime.GOOS {
	case "darwin":
		inis, _ = filepath.Glob(filepath.Join(home, "Library", "Preferences", "WSJT-X*.ini"))
	case "windows":
		for _, d := range wsjtxFolders(os.Getenv("LOCALAPPDATA")) {
			m, _ := filepath.Glob(filepath.Join(d, "WSJT-X*.ini"))
			inis = append(inis, m...)
		}
	default:
		inis, _ = filepath.Glob(filepath.Join(home, ".config", "WSJT-X*.ini"))
	}
	for _, p := range inis {
		if g := gridFromIni(p); g != "" {
			return g
		}
	}
	return ""
}

func gridFromIni(p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "MyGrid="); ok && isGrid(strings.ToUpper(strings.TrimSpace(v))) {
			return strings.ToUpper(strings.TrimSpace(v))
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// Maidenhead grids and great-circle distance

// gridCentre returns the latitude and longitude of a grid square's centre.
func gridCentre(g string) (lat, lon float64, ok bool) {
	g = strings.ToUpper(g)
	if !isGrid(g) {
		return 0, 0, false
	}
	lon = float64(g[0]-'A')*20 - 180 + float64(g[2]-'0')*2
	lat = float64(g[1]-'A')*10 - 90 + float64(g[3]-'0')
	if len(g) == 6 {
		lon += float64(g[4]-'A')*(2.0/24) + 1.0/24
		lat += float64(g[5]-'A')*(1.0/24) + 0.5/24
	} else {
		lon++
		lat += 0.5
	}
	return lat, lon, true
}

// distance in km and initial bearing in degrees from a to b.
func distance(lat1, lon1, lat2, lon2 float64) (km, bearing float64) {
	const r = 6371.0
	p1, p2 := lat1*math.Pi/180, lat2*math.Pi/180
	dp, dl := p2-p1, (lon2-lon1)*math.Pi/180
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	km = 2 * r * math.Asin(math.Min(1, math.Sqrt(a)))
	y := math.Sin(dl) * math.Cos(p2)
	x := math.Cos(p1)*math.Sin(p2) - math.Sin(p1)*math.Cos(p2)*math.Cos(dl)
	bearing = math.Mod(math.Atan2(y, x)*180/math.Pi+360, 360)
	return
}

// band names a frequency in MHz, or "" when WSJT-X didn't know it
// (it logs 0.000 while it has no rig frequency).
func band(mhz float64) string {
	if mhz <= 0 {
		return ""
	}
	for _, b := range []struct {
		lo, hi float64
		name   string
	}{
		{0.1357, 0.1378, "2200m"}, {0.472, 0.479, "630m"}, {1.8, 2.0, "160m"}, {3.5, 4.0, "80m"}, {5.25, 5.45, "60m"},
		{7.0, 7.3, "40m"}, {10.1, 10.15, "30m"}, {14.0, 14.35, "20m"}, {18.068, 18.168, "17m"}, {21.0, 21.45, "15m"},
		{24.89, 24.99, "12m"}, {28.0, 29.7, "10m"}, {50, 54, "6m"}, {70, 71, "4m"}, {144, 148, "2m"}, {222, 225, "1.25m"}, {420, 450, "70cm"},
	} {
		if mhz >= b.lo && mhz <= b.hi {
			return b.name
		}
	}
	return strconv.FormatFloat(mhz, 'f', 3, 64) + " MHz"
}
