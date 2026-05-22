# Pulse for Navidrome

Pulse is a Navidrome plugin that records your listening history and generates rich, Spotify Wrapped-style recaps for the week, month, and year. It tracks top artists, top tracks, top albums, listening streaks, peak listening days, time-of-day patterns, and your track obsession — all built from your real scrobble data.

## Features

- **Listening recaps** for any combination of weekly, monthly, and yearly periods
- **Top artists, tracks, and albums** ranked by play count
- **Track obsession** — the song you couldn't stop playing
- **Listening habits** — your peak day of the week and favourite time of day
- **Listening streak** — longest consecutive days with plays
- **Quick stats** — total plays, unique artists, unique tracks, daily average
- **Demo mode** — generate realistic preview data instantly, no history required
- **Multi-user** — scrobbles are stored per user
- **Zero external services** — everything runs inside Navidrome

---

## Viewing Your Stats — Important Note

**Pulse data is currently only visible in [Cirque](https://github.com/RFLundgren/cirque)**, an Android music app for Navidrome built specifically to read and render this format.

Other Subsonic clients (Symfonium, Finamp, DSub, etc.) will see the `Pulse-Data` playlist in your library but will treat it as a normal empty playlist — they have no knowledge of the JSON payload in the comment field. For another app to display Pulse data it would need to implement support for the format documented below. The JSON schema is open and stable, and any developer is welcome to add support.

---

## Requirements

- **Navidrome** with plugin support (build dated 2026-03-03 or later)
- A **Subsonic-compatible music player** that submits scrobbles (Symfonium, Finamp, DSub, Substreamer, etc.)
- The **Cirque** Android app to view your stats (see note above)

---

## Installation

### 1. Download the plugin

Download `pulse.ndp` from the [latest release](https://github.com/RFLundgren/pulse/releases) or directly from the repository:

```
pulse-plugin/pulse.ndp
```

### 2. Install in Navidrome

1. Open Navidrome in your browser and log in as an administrator
2. Go to **Settings → Plugins**
3. Click **Install Plugin** and upload `pulse.ndp`
4. The plugin will appear as **Pulse** with status *Loaded*

### 3. Configure

Click the settings icon next to Pulse and configure:

| Setting | Description | Default |
|---|---|---|
| **Navidrome Username** | Your Navidrome username. Scrobbles are attributed to this user if automatic detection fails. | — |
| **Weekly Snapshots** | Include a snapshot for each of the last 12 weeks | Off |
| **Monthly Snapshots** | Include a snapshot for each of the last 6 months | On |
| **Yearly Snapshots** | Include a snapshot for each of the last 3 years | On |
| **Write Demo Data** | Generate realistic fake stats so you can preview the display immediately | Off |
| **Clear Play History** | Delete all stored play logs on the next scheduler run — turn off again after clearing | Off |

### 4. Start scrobbling

Play music through any Subsonic-compatible app with scrobbling enabled. Pulse logs each completed track automatically. The scheduler runs every 5 minutes and writes an updated snapshot.

---

## How It Works

```
Music Player → Subsonic scrobble → Navidrome → Pulse plugin
                                                    ↓
                                            Stores play log in KV store
                                                    ↓
                                         Scheduler fires every 5 minutes
                                                    ↓
                                        Generates snapshot JSON payload
                                                    ↓
                                       Writes to "Pulse-Data" playlist comment
                                                    ↓
                                         Cirque app (or any client) reads it
```

Pulse creates a hidden playlist called **Pulse-Data** in your Navidrome library. The playlist comment field holds the full JSON payload. This is a read-only data channel — Pulse manages it automatically and you should not edit or delete this playlist.

---

## Viewing Your Stats

### Cirque

[Cirque](https://github.com/RFLundgren/cirque) is the only app that currently supports the Pulse format. It is an Android music app for Navidrome with a dedicated Pulse screen: animated time counter, artist cards with artwork, track obsession card, stats strip, listening habits, and more.

1. Install Cirque on your Android device
2. Connect it to your Navidrome server
3. Tap **Pulse** in the navigation
4. Select a period (Monthly, Yearly, Weekly)

### For Developers — Raw JSON

The snapshot data is stored as JSON in the `Pulse-Data` playlist comment. Any app can read it via the Subsonic API:

```
GET /rest/getPlaylist.view?id=<PULSE_DATA_PLAYLIST_ID>&u=admin&...
```

The comment field contains the full payload. See the JSON format section below for the schema. If you add Pulse support to another app, please open an issue or PR — we'd love to list it here.

---

## Snapshot JSON Format

```json
{
  "monthly": {
    "2026-05": {
      "period": "2026-05",
      "total_minutes": 347,
      "total_plays": 89,
      "unique_artists": 12,
      "unique_tracks": 54,
      "unique_albums": 18,
      "daily_avg_minutes": 11,
      "peak_day": "Saturday",
      "time_of_day": "Evening",
      "listening_streak": 7,
      "summary": "You listened to 347 minutes of music from 12 artists. Your top artist was Radiohead. You couldn't stop playing Exit Music (For a Film) by Radiohead.",
      "top_artists": [
        { "name": "Radiohead", "count": 23 },
        { "name": "Portishead", "count": 18 }
      ],
      "top_tracks": [
        { "track_name": "Exit Music (For a Film)", "artist": "Radiohead", "count": 5 },
        { "track_name": "Sour Times", "artist": "Portishead", "count": 4 }
      ],
      "top_albums": [
        { "name": "OK Computer", "count": 12 },
        { "name": "Dummy", "count": 9 }
      ],
      "obsession": {
        "track_name": "Exit Music (For a Film)",
        "artist": "Radiohead",
        "play_count": 5
      }
    }
  },
  "yearly": { ... },
  "weekly": { ... }
}
```

All fields except `period`, `total_minutes`, and `summary` are optional — clients should handle missing fields gracefully.

---

## Demo Mode

If you want to preview the display before you have real listening history:

1. Open plugin settings and enable **Write Demo Data**
2. Wait up to 5 minutes for the scheduler to fire
3. Your Pulse screen will show realistic example data
4. Disable **Write Demo Data** when you're ready to use real stats

> **Note:** Demo mode completely replaces the real snapshot while active. Your play history is preserved and will return when you turn demo mode off.

---

## Clearing Your History

To delete all stored play logs (for privacy or a fresh start):

1. Enable **Clear Play History** in plugin settings
2. Wait up to 5 minutes for the scheduler to run
3. **Immediately disable** Clear Play History again — leaving it on will delete new plays on every scheduler tick

---

## Troubleshooting

**Pulse screen shows "Collecting Data"**
The snapshot doesn't have enough data yet, or the plugin hasn't run. Play some music and wait 5–10 minutes. Use Demo Mode to verify the display is working while you accumulate real history.

**No config panel visible in plugin settings**
Some Navidrome builds do not display the config UI for scrobbler plugins. The plugin works fine with its defaults (Monthly and Yearly enabled). You can still use Demo Mode by triggering it via a restart if config isn't accessible.

**Scrobbles not being recorded**
- Confirm your music player has scrobbling enabled
- Check that the player is connected to the same Navidrome server
- Check Navidrome logs for `Pulse: Scrobble` entries — if absent, the player isn't submitting scrobbles

**Pulse-Data playlist keeps appearing**
This is expected — Pulse creates and manages this playlist automatically. Do not delete it; Pulse will recreate it on the next scheduler run.

---

## Permissions Used

| Permission | Why |
|---|---|
| `kvstore` | Store play logs and generated snapshots |
| `users` | Identify the admin user for API calls |
| `subsonicapi` | Create and update the Pulse-Data playlist |
| `scheduler` | Run every 5 minutes to generate snapshots |
| `config` | Read configured username and period settings |

---

## Building from Source

Requires [TinyGo](https://tinygo.org) 0.34 or later.

```bash
cd pulse-plugin

# Build the WASM binary
tinygo build -opt=2 -scheduler=none -no-debug \
  -o plugin.wasm -target wasip1 -buildmode=c-shared .

# Package into .ndp (standard zip)
zip pulse.ndp plugin.wasm manifest.json
```

On Windows (PowerShell):
```powershell
cd pulse-plugin
& "C:\tinygo\bin\tinygo.exe" build -opt=2 -scheduler=none -no-debug `
  -o plugin.wasm -target wasip1 -buildmode=c-shared .
Compress-Archive -Force -Path plugin.wasm,manifest.json -DestinationPath pulse_new.zip
Move-Item pulse_new.zip pulse.ndp
```

---

## Roadmap

- Genre breakdown (via Subsonic `getSong` API)
- Mood breakdown (via cross-referencing Mood plugin playlists)
- Artist artwork in snapshots
- Per-user payloads for multi-user servers

---

## License

MIT
