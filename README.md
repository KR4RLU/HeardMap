# HeardMap

**Everyone WSJT-X has heard, on a map.** HeardMap reads the decode logs WSJT-X already keeps (FT8, FT4, WSPR and its other modes) and puts every station you've received on a world map. Each one gets its distance, bearing, country and best signal report.

<img src="docs/screenshot.png" alt="HeardMap showing 452 stations from 16 countries on a world map, with a list sorted by time heard" width="900">

It's made for listening. You don't need to transmit, make contacts or upload anything. Leave WSJT-X decoding, open HeardMap, and see how far your antenna hears.

## What it shows

- **A world map** with a dot for every station that sent its grid square, coloured by band. Pinch the trackpad or use the mouse wheel to zoom, drag or two-finger scroll to move, and click a dot to jump to that station in the list and see the great-circle path from you.
- **A list** of every station: call sign (it links to QRZ.com), country with its flag, grid, distance, bearing, bands, best SNR and when you last heard it. Click a heading to sort.
- **Distances in km or miles**: the button at the top switches them.
- **Totals:** stations, countries, grid squares, stations **new** in this period, and the furthest one heard.
- **Filters:** last hour, today, 24 hours, 7 days or everything, by band and by mode, and a search for call, country or grid.

It follows WSJT-X live. New decodes show up within a few seconds.

## How it works

- WSJT-X writes everything it decodes to `ALL.TXT`, and WSPR spots to `ALL_WSPR.TXT`. HeardMap **only reads** these files. It never changes them, never talks to your radio, and **never transmits**.
- Your own transmissions are skipped. A station counts when it sent the message: in `K1ABC W9XYZ EN52` that's W9XYZ.
- **Location** comes from the grid square in the message, at the centre of that square. Stations that sent no grid square are listed but can't go on the map.
- **Country** comes from the call sign prefix, using the ITU allocation table. That's the country that issued the licence, not the DXCC entity, so KH6 (Hawaii) shows as United States. Flags are emoji, so on Windows they may show as two letters (US, GB) instead of a picture.
- **Your grid** is read from WSJT-X's settings. You can change it at the top right.

Everything runs on your computer at `127.0.0.1`. Nothing is sent anywhere. The only links that leave your computer are the QRZ.com look-ups you click.

## Download

Get the file for your computer from the **[Releases](../../releases)** page. You don't need to install Go or anything else, but you do need [WSJT-X](https://wsjt.sourceforge.io/wsjtx.html).

| Computer | File |
|---|---|
| Mac (Apple silicon or Intel, macOS 11 or later) | `HeardMap-…-macOS.zip` |
| Windows PC | `HeardMap-…-windows-amd64.zip` (`arm64` for Windows on Arm) |
| Linux | `HeardMap-…-linux-amd64.tar.gz` (`arm64` for a Raspberry Pi 4/5 with 64-bit OS) |

`SHA256SUMS.txt` lets you check the download is intact.

### Mac

1. Unzip it and drag **HeardMap** into **Applications**.
2. **The first time only:** HeardMap isn't signed with a paid Apple certificate, so macOS says it "can't be opened". Right-click (or Control-click) HeardMap, choose **Open**, then **Open** again. On newer macOS versions, go to **System Settings → Privacy & Security** after the warning and click **Open Anyway**.
3. After that it opens normally. It opens in its own window and quits when you close the window.

### Windows

1. Unzip it, open the folder and double-click **HeardMap.exe**.
2. **The first time only:** Windows may show "Windows protected your PC". Click **More info**, then **Run anyway**.
3. It opens in a Chrome or Edge window. Close the window to quit.

### Linux

```
tar -xzf HeardMap-*-linux-amd64.tar.gz
./HeardMap-*-linux-amd64/HeardMap
```

It opens in Chrome or Chromium if installed, otherwise your default browser.

### Where it looks for WSJT-X

HeardMap reads every WSJT-X folder it finds, so if you run WSJT-X with `--rig-name` for more than one radio, all of them show up together:

| System | Folders |
|---|---|
| macOS | `~/Library/Application Support/WSJT-X` and `WSJT-X - <rig name>` |
| Windows | `%LOCALAPPDATA%\WSJT-X` and `WSJT-X - <rig name>` |
| Linux | `~/.local/share/WSJT-X` and `WSJT-X - <rig name>` |

If your files are somewhere else, start HeardMap with `-dir` and that folder.

## Building

HeardMap is written in Go (1.22 or later) and uses only Go's standard library.

```
go test ./...
go build -o HeardMap .
sh installer/macos/build-app.sh   # macOS: dist/HeardMap.app, Apple silicon and Intel
sh installer/build-release.sh     # every download, into dist/release
```

`-serve` prints the address and serves without opening a window.

## Credits

- Map outlines: [Natural Earth](https://www.naturalearthdata.com/), 1:110m countries (public domain).
- WSJT-X is by Joe Taylor, K1JT, and the WSJT Development Group. HeardMap isn't part of WSJT-X. It just reads its logs.

## Author

Robert, KR4RLU. Made with help from Claude (Anthropic). 73!

## Licence

MIT. See [LICENSE](LICENSE).
