# Pulse for Navidrome

Pulse is a Navidrome plugin that records your listening history and generates rich, Spotify Wrapped-style recaps for the week, month, and year. It tracks top artists, tracks, albums, genres, moods, listening streaks, peak listening days, time-of-day patterns, your track obsession, and artist artwork — all built from your real scrobble data with no external services required.

## Features

- **Listening recaps** for any combination of weekly, monthly, and yearly periods
- **Top artists** with artwork (fetched from Last.fm or Navidrome-hosted cover art)
- **Top tracks and albums** ranked by play count
- **Top genres** derived from your Navidrome track metadata
- **Mood breakdown** — see how your listening splits across moods like Chill, Energetic, Happy, and more (requires the Navidrome Mood plugin or manually curated mood playlists)
- **Track obsession** — the song you couldn't stop playing
- **Listening habits** — your peak day of the week, favourite time of day, weekday vs weekend split, daypart breakdown, and hourly listening patterns
- **Listening streak** — longest consecutive days with plays
- **Quick stats** — total plays, unique artists, unique tracks, unique albums, daily average
- **Diversity metrics** � variety score, repeat ratio, and concentration signals that show whether a period was broad, balanced, or driven by a tight rotation of favourites
- **Demo mode** — generate realistic preview data instantly, no history required
- **Library recency** � recent additions vs long-owned favourites, using cached library-added timestamps when Navidrome provides them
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
| **UTC Offset (hours)** | Your local UTC offset so peak day and time-of-day reflect your timezone. Examples: `10` for UTC+10, `-5` for UTC-5, `5.5` for UTC+5:30. Leave blank for UTC. | — |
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
                                  Fetches genres + artwork via Subsonic API
                                     (results cached in KV after first run)
                                                    ↓
                                        Generates snapshot JSON payload
                                                    ↓
                                       Writes to "Pulse-Data" playlist comment
                                                    ↓
                                         Cirque app (or any client) reads it
```

Pulse creates a playlist called **Pulse-Data** in your Navidrome library. The playlist comment field holds the full JSON payload. This is a read-only data channel — Pulse manages it automatically and you should not edit or delete this playlist.

### Track metadata enrichment

On each scheduler run Pulse calls `getSong` for any track it hasn't seen before to retrieve its genre plus its created/added timestamp from Navidrome's metadata. Results are cached in the KV store, so after the first run the metadata lookup costs zero extra API calls.

### Mood breakdown

Pulse looks for playlists in your Navidrome library named **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** (exact name, case-insensitive). It reads the track IDs from each matching playlist and cross-references them with your play history to compute a mood play count per period.

The easiest way to get these playlists is to install the **[Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin)**, which automatically creates and maintains them based on your library's audio features. Alternatively you can create the playlists manually and curate them yourself. Either way, once the playlists exist and contain tracks, Pulse will pick them up on the next scheduler run with no additional configuration.

### Artist artwork

Pulse calls `getArtistInfo2` to retrieve the artist's image URL from Last.fm (if Navidrome is configured with a Last.fm API key). If no external image is available it falls back to Navidrome's own cover art endpoint. Artwork URLs are cached in the KV store per artist.

---

## Viewing Your Stats

### Cirque

[Cirque](https://github.com/RFLundgren/cirque) is the only app that currently supports the Pulse format. It is an Android music app for Navidrome with a dedicated Pulse screen: animated time counter, artist cards with artwork, track obsession card, stats strip, listening habits, genre chips, and more.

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
      "weekday_weekend_breakdown": [
        { "name": "Weekday", "count": 61 },
        { "name": "Weekend", "count": 28 }
      ],
      "daypart_breakdown": [
        { "name": "Morning", "count": 9 },
        { "name": "Afternoon", "count": 21 },
        { "name": "Evening", "count": 43 },
        { "name": "Night", "count": 16 }
      ],
      "hourly_breakdown": [
        { "name": "07:00", "count": 4 },
        { "name": "12:00", "count": 11 },
        { "name": "18:00", "count": 18 },
        { "name": "21:00", "count": 23 }
      ],
      "summary": "You listened to 347 minutes of music from 12 artists. Your top artist was Radiohead. You couldn't stop playing Exit Music (For a Film) by Radiohead.",
      "variety_score": 68,
      "repeat_ratio": 39,
      "artist_concentration": 26,
      "album_concentration": 14,
      "genre_concentration": 38,
      "library_recency_breakdown": [
        { "name": "Recent additions", "count": 33 },
        { "name": "Long-owned", "count": 56 }
      ],
      "recent_additions_ratio": 37,
      "top_artists": [
        { "name": "Radiohead", "count": 23, "image_url": "https://lastfm.freetls.fastly.net/..." },
        { "name": "Portishead", "count": 18, "image_url": "rest/getCoverArt.view?id=ar-abc123" }
      ],
      "top_tracks": [
        { "track_name": "Exit Music (For a Film)", "artist": "Radiohead", "count": 5 },
        { "track_name": "Sour Times", "artist": "Portishead", "count": 4 }
      ],
      "top_albums": [
        { "name": "OK Computer", "count": 12 },
        { "name": "Dummy", "count": 9 }
      ],
      "top_genres": [
        { "name": "Alternative Rock", "count": 34 },
        { "name": "Trip Hop", "count": 21 },
        { "name": "Electronic", "count": 14 }
      ],
      "mood_breakdown": [
        { "name": "Chill", "count": 24 },
        { "name": "Melancholy", "count": 18 },
        { "name": "Energetic", "count": 11 }
      ],
      "obsession": {
        "track_name": "Exit Music (For a Film)",
        "artist": "Radiohead",
        "play_count": 5
      }
    }
  },
  "yearly": { "...": "..." },
  "weekly": { "...": "..." }
}
```

All fields except `period`, `total_minutes`, and `summary` are optional — clients should handle missing fields gracefully. The richer time-analysis arrays (`weekday_weekend_breakdown`, `daypart_breakdown`, and `hourly_breakdown`), diversity metrics (`variety_score`, `repeat_ratio`, `artist_concentration`, `album_concentration`, and `genre_concentration`), and library-recency fields (`library_recency_breakdown` and `recent_additions_ratio`) are additive and may be absent in older snapshots or clients. The `image_url` on artists may be an absolute URL (Last.fm CDN) or a relative Navidrome path; clients should append Subsonic auth parameters to relative paths.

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

**Artist artwork not appearing**
Artist artwork requires either a Last.fm API key configured in Navidrome (for external images) or locally stored cover art. If neither is available the artist card will show a letter placeholder. Artwork is fetched and cached on the first scheduler run after a track is scrobbled.

**Genres not appearing**
Genres are read from your Navidrome track metadata. If your library has no genre tags, no genres will appear. Genre data is fetched and cached progressively — it may take a few scheduler runs to cover all tracks in your history.

**Mood breakdown not appearing**
Mood breakdown requires playlists named **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** (case-insensitive) to exist in your Navidrome library with tracks in them. The easiest way to get these is to install the [Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin), which creates and maintains them automatically. You can also create them manually. Once the playlists exist, wait up to 5 minutes for the next scheduler run.

**Pulse-Data playlist is visible in my library**
This is expected — Pulse creates a regular playlist to store its data and it will appear in your library alongside your other playlists. Do not delete it; Pulse will recreate it on the next scheduler run.

---

## Permissions Used

| Permission | Why |
|---|---|
| `kvstore` | Store play logs, genre cache, artwork cache, and generated snapshots |
| `users` | Identify the admin user for API calls |
| `subsonicapi` | Fetch track genres and artist artwork; create and update the Pulse-Data playlist |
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

- Per-user payloads for multi-user servers

---

## License

MIT

