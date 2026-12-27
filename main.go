// HeardMap shows every station WSJT-X has decoded (FT8, FT4, WSPR and the
// other modes it logs) on a world map, with distance, country and a list of
// new stations. It only reads WSJT-X's log files and never transmits.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const appName = "HeardMap"

const appVersion = "0.1.1"

//go:embed ui
var uiFiles embed.FS

//go:embed LICENSE
var licenseText string

type App struct {
	log      *Log
	dir      string // "" means every WSJT-X folder in the usual place
	token    string
	mu       sync.Mutex
	lastSeen time.Time
	found    []string
}

func main() {
	serve := flag.Bool("serve", false, "print the address and serve, without opening a window")
	listen := flag.String("listen", "127.0.0.1:0", "address to listen on")
	dir := flag.String("dir", "", "folder holding WSJT-X's ALL.TXT and ALL_WSPR.TXT (default: every WSJT-X folder, including --rig-name ones)")
	flag.Parse()

	b := make([]byte, 16)
	rand.Read(b)
	app := &App{log: newLog(wsjtxGrid()), dir: *dir, token: hex.EncodeToString(b), lastSeen: time.Now()}
	app.read()
	go func() {
		for {
			time.Sleep(5 * time.Second)
			app.read()
		}
	}()
	l, err := net.Listen("tcp", *listen)
	if err != nil {
		fmt.Fprintln(os.Stderr, "HeardMap could not start:", err)
		os.Exit(1)
	}
	url := fmt.Sprintf("http://%s/?t=%s", l.Addr(), app.token)
	go http.Serve(l, app.routes(l.Addr().String()))
	if *serve {
		fmt.Println(url)
		select {}
	}
	if !openWindow(url) {
		fmt.Println("Open this in a browser:", url)
		select {}
	}
	for { // stop once the page has gone quiet
		time.Sleep(3 * time.Second)
		app.mu.Lock()
		quiet := time.Since(app.lastSeen) > 12*time.Second
		app.mu.Unlock()
		if quiet {
			closeWindow()
			return
		}
	}
}

// folders is where to look: the -dir folder, or every WSJT-X folder found.
func (a *App) folders() []string {
	if a.dir != "" {
		return []string{a.dir}
	}
	return wsjtxFolders(filepath.Dir(wsjtxDir()))
}

func (a *App) read() {
	var found []string
	for _, d := range a.folders() {
		for _, f := range []struct {
			name  string
			parse func(io.Reader, func(Decode))
		}{{"ALL.TXT", parseAll}, {"ALL_WSPR.TXT", parseWSPR}} {
			if a.log.Follow(filepath.Join(d, f.name), f.parse) == nil {
				found = append(found, filepath.Base(d)+"/"+f.name)
			}
		}
	}
	a.mu.Lock()
	a.found = found
	a.mu.Unlock()
}

func (a *App) routes(host string) http.Handler {
	mux := http.NewServeMux()
	ui, _ := fs.Sub(uiFiles, "ui")
	mux.Handle("/", http.FileServer(http.FS(ui)))
	mux.HandleFunc("/api/stations", func(w http.ResponseWriter, r *http.Request) {
		a.read()
		reply(w, a.log.Stations())
	})
	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var q struct{ Home string }
			if json.NewDecoder(r.Body).Decode(&q) == nil {
				if g := strings.ToUpper(strings.TrimSpace(q.Home)); isGrid(g) {
					a.log.SetHome(g)
				}
			}
		}
		a.mu.Lock()
		found := a.found
		a.mu.Unlock()
		a.log.mu.Lock()
		home := a.log.home
		a.log.mu.Unlock()
		lat, lon, _ := gridCentre(home)
		reply(w, map[string]any{"home": home, "homeLat": lat, "homeLon": lon, "dir": tidyPath(a.where()), "found": found, "version": appVersion, "license": licenseText})
	})
	mux.HandleFunc("/api/open", func(w http.ResponseWriter, r *http.Request) {
		// Opens a QRZ.com look-up in the user's own browser: links in the app
		// window would replace HeardMap itself. Only QRZ pages, only call signs.
		var q struct{ Call string }
		if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&q) != nil || !isLookupCall(q.Call) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		reply(w, map[string]bool{"ok": openBrowser("https://www.qrz.com/db/" + url.PathEscape(strings.ToUpper(q.Call)))})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host { // refuse other web sites that point a name here
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.Header.Get("X-Token") != a.token {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		a.mu.Lock()
		a.lastSeen = time.Now()
		a.mu.Unlock()
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// tidyPath shows the home folder as ~, so a screenshot doesn't show the user name.
func tidyPath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" && strings.HasPrefix(p, home) {
		return "~" + p[len(home):]
	}
	return p
}

// where names the folder HeardMap reads, for the page.
func (a *App) where() string {
	if a.dir != "" {
		return a.dir
	}
	return filepath.Dir(wsjtxDir())
}
