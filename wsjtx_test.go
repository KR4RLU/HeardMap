package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSender(t *testing.T) {
	cases := []struct{ msg, call, grid string }{
		{"CQ N5LOW EL29", "N5LOW", "EL29"},
		{"CQ POTA K4ABC EM90", "K4ABC", "EM90"},
		{"CQ DX JA1XYZ PM95", "JA1XYZ", "PM95"},
		{"CQ 239 W1AW FN31", "W1AW", "FN31"},
		{"N8NVL KE2UK RR73", "KE2UK", ""},
		{"NF3R K5IK EL29", "K5IK", "EL29"},
		{"N4GW WB0SFT R-12", "WB0SFT", ""},
		{"<W1AW/4> K1ABC -10", "K1ABC", ""},
		{"K1ABC <W1AW/4> R-05", "W1AW/4", ""},
		{"CQ VP2E/W1XYZ", "VP2E/W1XYZ", ""},
		{"CQ CO8LY FL20", "CO8LY", "FL20"},
		{"K1ABC RR73; W9XYZ <KH1/KH7Z> -08", "", ""},
		{"TNX 73 GL", "", ""},
		{"CQ", "", ""},
		{"CQ K1ABC FN42AB", "K1ABC", "FN42AB"},
	}
	for _, c := range cases {
		call, grid := sender(c.msg)
		if call != c.call || grid != c.grid {
			t.Errorf("%q: got %q %q, want %q %q", c.msg, call, grid, c.call, c.grid)
		}
	}
}

func TestParse(t *testing.T) {
	all := `261222_195030    14.074 Rx FT8    -12  0.2  704 N8NVL KE2UK RR73
261222_195030    14.074 Rx FT8    -15  0.3  641 CQ N5LOW EL29
261222_195045    14.074 Tx FT8      0  0.0 1500 CQ N0CALL FN31
261222_195100    28.074 Rx FT8     -3  0.3  641 CQ N5LOW EL29
261222_195115    14.080 Rx FT4    -20  0.1 1200 CQ CO8LY FL20
garbage line
`
	wspr := `261222 2010 -28 -0.06  14.0971598  KE6VNI EN72 23          0  0.21  1  1    0  0  33   331  -137
261222 2012 -25  0.00  14.0971000  0Q1ABC FN20 13          0  0.21  1  1    0  0  33   331  -137
`
	lg := newLog("EL98")
	parseAll(strings.NewReader(all), lg.add)
	parseWSPR(strings.NewReader(wspr), lg.add)
	st := map[string]Station{}
	for _, s := range lg.Stations() {
		st[s.Call] = s
	}
	if len(st) != 4 {
		t.Fatalf("want 4 stations (KE2UK N5LOW CO8LY KE6VNI), got %v", len(st))
	}
	if _, ok := st["N0CALL"]; ok {
		t.Error("our own transmissions must not count")
	}
	n := st["N5LOW"]
	if n.Count != 2 || n.BestSNR != -3 || strings.Join(n.Bands, ",") != "10m,20m" || n.Grid != "EL29" {
		t.Errorf("N5LOW: %+v", n)
	}
	if st["CO8LY"].Modes[0] != "FT4" || st["KE6VNI"].Modes[0] != "WSPR" {
		t.Error("modes wrong")
	}
	if st["KE2UK"].HasLoc {
		t.Error("KE2UK sent no grid")
	}
}

func TestGrid(t *testing.T) {
	lat, lon, ok := gridCentre("FN31")
	if !ok || math.Abs(lat-41.5) > 1e-9 || math.Abs(lon+73) > 1e-9 {
		t.Errorf("FN31 centre %v %v", lat, lon)
	}
	// FN31 (Connecticut) to IO91 (London): about 5,500 km, bearing about 51°
	a, b, _ := gridCentre("FN31")
	c, d, _ := gridCentre("IO91")
	km, brg := distance(a, b, c, d)
	if km < 5300 || km > 5700 || brg < 45 || brg > 60 {
		t.Errorf("FN31-IO91: %.0f km %.0f°", km, brg)
	}
	if band(14.074) != "20m" || band(146.52) != "2m" || band(0) != "" {
		t.Error("band names")
	}
}

func TestCountryCode(t *testing.T) {
	for call, want := range map[string]string{"KR4RLU": "US", "VE3XYZ": "CA", "G4ABC": "GB", "OE8DDX": "AT", "VP2E/W1XYZ": "AI", "VP2MAA": "MS", "ZF1AB": "KY", "1A0KM": ""} {
		if _, got := lookupCountry(call); got != want {
			t.Errorf("%s: %q, want %q", call, got, want)
		}
	}
}

func TestCountry(t *testing.T) {
	for call, want := range map[string]string{
		"KR4RLU": "United States", "AA1ZZ": "United States", "KH6ABC": "United States", "VE3XYZ": "Canada", "VA7ABC": "Canada",
		"G4ABC": "United Kingdom", "2E0XYZ": "United Kingdom", "M0ABC": "United Kingdom", "OE8DDX": "Austria", "HA1BF": "Hungary",
		"CX6TU": "Uruguay", "CO8LY": "Cuba", "JA1XYZ": "Japan", "DL1ABC": "Germany", "LF1NSC": "Norway", "3DA0ABC": "Eswatini",
		"3D2XX": "Fiji", "VP2E/W1XYZ": "Anguilla", "VP2MAA": "Montserrat", "VP9AB": "Bermuda", "ZB2AB": "Gibraltar", "VP5AB": "Turks and Caicos Islands",
		"W1AW/9WI": "United States", "W1AW/7NV": "United States", "W6/UT5UF": "United States", "9W2AB": "Malaysia", "DL1ABC/9W": "Malaysia", "W1XYZ/P": "United States", "DL1ABC/OE": "Austria", "W1AW/4": "United States",
		"EA8ABC": "Spain", "PY2XX": "Brazil", "ZL1AB": "New Zealand", "VK2XX": "Australia", "ZS6AB": "South Africa", "4X1AB": "Israel",
		"SU1AB": "Egypt", "S57AB": "Slovenia", "LU1AB": "Argentina", "XE1AB": "Mexico", "YV5AB": "Venezuela",
	} {
		if got := countryOf(call); got != want {
			t.Errorf("%s: %q, want %q", call, got, want)
		}
	}
}

func TestFolders(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"WSJT-X", "WSJT-X - IC705", "WSJT-X - FT991A", "WSJT-X backup", "JTDX"} {
		os.Mkdir(filepath.Join(d, n), 0o755)
	}
	os.WriteFile(filepath.Join(d, "WSJT-X - file"), nil, 0o644) // a file, not a folder
	got := wsjtxFolders(d)
	var names []string
	for _, g := range got {
		names = append(names, filepath.Base(g))
	}
	if strings.Join(names, "|") != "WSJT-X|WSJT-X - FT991A|WSJT-X - IC705" {
		t.Errorf("folders: %v", names)
	}
}

func TestTwoRigs(t *testing.T) {
	d := t.TempDir()
	a, b := filepath.Join(d, "WSJT-X"), filepath.Join(d, "WSJT-X - IC705")
	os.Mkdir(a, 0o755)
	os.Mkdir(b, 0o755)
	os.WriteFile(filepath.Join(a, "ALL.TXT"), []byte("261222_195030    14.074 Rx FT8    -15  0.3  641 CQ N5LOW EL29\n"), 0o644)
	os.WriteFile(filepath.Join(b, "ALL.TXT"), []byte("261222_195100     7.074 Rx FT8     -5  0.3  641 CQ G4ABC IO91\n"), 0o644)
	lg := newLog("EL98")
	for _, f := range wsjtxFolders(d) {
		lg.Follow(filepath.Join(f, "ALL.TXT"), parseAll)
	}
	if n := len(lg.Stations()); n != 2 {
		t.Errorf("want stations from both rigs, got %d", n)
	}
}

func TestAbout(t *testing.T) {
	if !strings.HasPrefix(licenseText, "MIT License") || !strings.Contains(licenseText, "Robert, KR4RLU") {
		t.Errorf("embedded licence: %.40q", licenseText)
	}
	page, err := uiFiles.ReadFile("ui/index.html")
	if err != nil || !strings.Contains(string(page), `id="about"`) || !strings.Contains(string(page), "Robert, KR4RLU") {
		t.Errorf("About panel missing from index.html (%v)", err)
	}
}

func TestNoFrequency(t *testing.T) {
	lg := newLog("")
	lg.add(Decode{time.Now(), 0, "FT8", -9, "VP2MAA", ""})
	b, _ := json.Marshal(lg.Stations())
	if !strings.Contains(string(b), `"bands":[]`) {
		t.Errorf("station heard at 0.000 MHz: %s", b)
	}
}
