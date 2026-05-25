# Pulse for Navidrome

Pulse is a Navidrome plugin that records your listening history and generates rich, Spotify Wrapped-style recaps for weekly, monthly, and yearly periods. It tracks top artists, tracks, albums, and genres; listening streaks; peak days and times; weekday vs weekend splits; hourly patterns; session counts; diversity metrics; your track obsession; and artist artwork — all built from your real scrobble data with no external services required.

---

## Table of Contents

- [Features](#features)
- [What Pulse Does NOT Do](#what-pulse-does-not-do)
- [Currently Supported Clients](#currently-supported-clients)
- [Requirements](#requirements)
- [Installation](#installation)
- [Configuration](#configuration)
- [How It Works](#how-it-works)
- [Demo Mode](#demo-mode)
- [Clearing Your History](#clearing-your-history)
- [For Developers — Adding Pulse Support](#for-developers--adding-pulse-support)
- [JSON Field Reference](#json-field-reference)
- [Troubleshooting](#troubleshooting)
- [Permissions Used](#permissions-used)
- [Building from Source](#building-from-source)
- [License](#license)

---

## Features

- **Listening recaps** for any combination of weekly (last 12), monthly (last 6), and yearly (last 3) periods
- **Top artists** with artwork fetched from Last.fm or Navidrome's own cover art endpoint
- **Top tracks and albums** ranked by play count
- **Top genres** derived from your Navidrome track metadata
- **Mood breakdown** — how your listening splits across moods like Chill, Energetic, Happy, and more (requires mood playlists; see below)
- **Track obsession** — the one song you couldn't stop playing
- **Listening habits** — peak day of the week, favourite time of day (Morning / Afternoon / Evening / Night), weekday vs weekend split, time-of-day breakdown by daypart, and hourly listening patterns across all 24 hours
- **Listening streak** — longest consecutive days with at least one play
- **Session detection** — number of distinct listening sessions (30-minute gap threshold), average session length, and your longest session including what day and time it fell on
- **Days listened** — how many days in the period had at least one play vs total days
- **Quick stats** — total plays, unique artists, unique tracks, unique albums, daily average minutes
- **Diversity metrics** — variety score (0–100), repeat ratio, and artist/album/genre concentration signals
- **Library recency** — how your plays split between recent additions and long-owned tracks
- **Multi-user** — scrobbles are stored and attributed per user
- **Demo mode** — generate realistic preview data instantly without needing any real history
- **Zero external services** — everything runs inside Navidrome's plugin sandbox

---

## What Pulse Does NOT Do

It is just as important to understand what Pulse cannot do given the constraints of the Navidrome plugin system:

- **No audio analysis.** Pulse has no access to your audio files. Mood detection is based on playlist membership, not audio features. Genre data comes from your track metadata tags, not from any analysis engine.
- **No external API calls.** Navidrome's WASM plugin runtime does not expose an HTTP send capability. Pulse cannot reach out to Last.fm, MusicBrainz, or any other external service directly. Artist artwork comes from `getArtistInfo2` which Navidrome itself proxies via its own configured Last.fm key.
- **No real-time updates.** The snapshot is regenerated on a 5-minute scheduler tick. There is no live listening view or push notification.
- **No cross-user aggregation.** Each snapshot is for a single user. There is no server-wide or social listening view.
- **No playback control.** Pulse is purely a statistics and reporting plugin.
- **No data export beyond JSON.** The entire dataset lives in the `Pulse-Data` playlist comment field. There is no CSV export, no webhook, and no database outside the Navidrome KV store.
- **No historical replay.** Pulse can only see plays that happened after the plugin was installed. It cannot import historical data from Last.fm or other services.

---

## Currently Supported Clients

**Pulse data is currently only visible in [Cirque](https://github.com/RFLundgren/Cirque)**, an Android music app for Navidrome built specifically to read and render this format.

Other Subsonic clients (Symfonium, Finamp, DSub, Substreamer, etc.) will see the `Pulse-Data` playlist in their library but treat it as a normal empty playlist — they have no knowledge of the JSON payload stored in the comment field.

If you build Pulse support into another app, please open an issue or PR and we will list it here. The JSON schema is documented in full below and is designed to be stable and straightforward to consume.

---

## Requirements

- **Navidrome** with plugin support (build dated 2026-03-03 or later)
- A **Subsonic-compatible music player** that submits scrobbles to Navidrome (Symfonium, Finamp, DSub, Substreamer, Cirque, etc.)
- The **Cirque** Android app to view your stats, or a custom client you have built yourself

---

## Installation

### 1. Download

Download `pulse.ndp` from the [latest release](https://github.com/RFLundgren/pulse/releases) or directly from the repository at `pulse-plugin/pulse.ndp`.

### 2. Install in Navidrome

1. Open Navidrome in your browser and sign in as an administrator
2. Go to **Settings → Plugins**
3. Click **Install Plugin** and upload `pulse.ndp`
4. The plugin will appear as **Pulse** with status *Loaded*

> **Important:** Always upload the file named `pulse.ndp`. Navidrome uses the filename as the plugin's internal ID. Uploading as a different name (e.g. `pulse-v2.ndp`) creates a completely separate plugin with its own isolated KV store, meaning it will not see plays recorded by the original plugin.

### 3. Configure

Click the settings icon next to Pulse and set your options (see [Configuration](#configuration) below).

### 4. Start scrobbling

Play music through any Subsonic-compatible app with scrobbling enabled. Pulse logs each completed track automatically. The scheduler runs every 5 minutes and writes an updated snapshot to the `Pulse-Data` playlist.

---

## Configuration

| Setting | Description | Default |
|---|---|---|
| **Navidrome Username** | Your Navidrome username. Scrobbles are attributed to this user if automatic detection fails. | — |
| **UTC Offset (hours)** | Your local UTC offset so peak day, time-of-day, and hourly breakdowns reflect your timezone. Examples: `10` for UTC+10, `-5` for UTC-5, `5.5` for UTC+5:30. Leave blank for UTC. | UTC |
| **Weekly Snapshots** | Generate a snapshot for each of the last 12 ISO weeks | Off |
| **Monthly Snapshots** | Generate a snapshot for each of the last 6 calendar months | On |
| **Yearly Snapshots** | Generate a snapshot for each of the last 3 calendar years | On |
| **Write Demo Data** | Replace real snapshots with realistic fake data so you can preview the display before you have listening history | Off |
| **Clear Play History** | Delete all stored play logs on the next scheduler run. **Turn this off again immediately after clearing.** | Off |

---

## How It Works

```
Music Player ──scrobble──► Navidrome ──► Pulse plugin
                                               │
                                    Records play in KV store
                                               │
                                   Scheduler fires every 5 min
                                               │
                              Fetches track genres via getSong API
                              (cached in KV after first lookup)
                                               │
                            Fetches artist artwork via getArtistInfo2
                            (Last.fm proxy or cover art; cached in KV)
                                               │
                              Reads mood playlists (Happy, Chill, etc.)
                              to cross-reference with play history
                                               │
                               Detects listening sessions using
                               30-minute gap threshold
                                               │
                            Computes snapshot JSON for each period
                                               │
                         Writes JSON to "Pulse-Data" playlist comment
                                               │
                              Cirque (or any client) reads via
                              Subsonic getPlaylist API
```

### The Pulse-Data playlist

Pulse creates a playlist named **Pulse-Data** in your Navidrome library. This playlist's comment field holds the full JSON payload. It is a read-only data channel — Pulse manages it automatically. Do not delete it; it will be recreated on the next scheduler run.

### Track metadata enrichment

On each scheduler run Pulse calls `getSong` for any track it has not seen before to retrieve its genre and library-added timestamp. Results are cached in the KV store, so after the initial warmup period each subsequent run costs zero extra API calls for known tracks.

### Session detection

Pulse groups your play log entries into listening sessions using a **30-minute inactivity gap**. If two consecutive plays (ordered by timestamp) are more than 30 minutes apart, that marks the boundary between sessions. From those sessions it computes: total session count, average session length in minutes, and the longest session (including the day of the week and time of day it occurred).

### Mood breakdown

Pulse looks for playlists in your Navidrome library named **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** (exact name, case-insensitive). It reads the track IDs from each matching playlist and cross-references them against your play history to compute a mood play count per period.

The easiest way to get these playlists is to install the **[Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin)**, which automatically creates and maintains them based on audio feature data. Alternatively you can create and curate the playlists manually. Once they exist and contain tracks, Pulse will pick them up on the next scheduler run — no additional configuration needed.

### Artist artwork

Pulse calls `getArtistInfo2` to retrieve the artist's image URL from Last.fm (if Navidrome is configured with a Last.fm API key). If no external image is available it falls back to Navidrome's own cover art endpoint. Artwork URLs are cached in the KV store per artist and are refreshed if the cached value is blank.

---

## Demo Mode

If you want to preview the display before you have real listening history:

1. Open plugin settings and enable **Write Demo Data**
2. Wait up to 5 minutes for the scheduler to fire
3. Your Pulse client will show realistic example data for all enabled periods
4. Disable **Write Demo Data** when you are ready to use real stats

> Demo mode completely replaces the real snapshot while active. Your play history is preserved in the KV store and will return the moment you turn demo mode off.

---

## Clearing Your History

To delete all stored play logs (for privacy or a fresh start):

1. Enable **Clear Play History** in plugin settings
2. Wait up to 5 minutes for the scheduler to run
3. **Immediately disable Clear Play History** — leaving it on will delete every new play on each subsequent scheduler tick

---

## For Developers — Adding Pulse Support

If you want to add Pulse support to your own Navidrome client, here is everything you need.

### Reading the data

Pulse stores its snapshot as JSON in the `comment` field of a playlist named **Pulse-Data**. Read it using the standard Subsonic API:

**Step 1 — Find the playlist ID:**
```
GET /rest/getPlaylists.view?u=USER&t=TOKEN&s=SALT&v=1.16.1&c=MyApp&f=json
```
Find the entry with `name == "Pulse-Data"` and note its `id`.

**Step 2 — Read the snapshot:**
```
GET /rest/getPlaylist.view?id=PULSE_DATA_ID&u=USER&t=TOKEN&s=SALT&v=1.16.1&c=MyApp&f=json
```
The `playlist.comment` field contains the full JSON payload.

### Payload structure

The top-level object has up to three keys — `weekly`, `monthly`, and `yearly` — each containing a map from period key to snapshot object.

```
Period key format:
  weekly  → "2026-W21"   (ISO 8601 week, e.g. year-W##)
  monthly → "2026-05"    (year-month)
  yearly  → "2026"       (year)
```

```json
{
  "monthly": {
    "2026-05": { ...snapshot... },
    "2026-04": { ...snapshot... }
  },
  "yearly": {
    "2026": { ...snapshot... }
  },
  "weekly": {
    "2026-W21": { ...snapshot... }
  }
}
```

### Complete snapshot example

```json
{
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
    { "name": "Morning",   "count": 9  },
    { "name": "Afternoon", "count": 21 },
    { "name": "Evening",   "count": 43 },
    { "name": "Night",     "count": 16 }
  ],
  "hourly_breakdown": [
    { "name": "07:00", "count": 4  },
    { "name": "12:00", "count": 11 },
    { "name": "18:00", "count": 18 },
    { "name": "21:00", "count": 23 }
  ],
  "variety_score": 68,
  "repeat_ratio": 39,
  "artist_concentration": 26,
  "album_concentration": 14,
  "genre_concentration": 38,
  "library_recency_breakdown": [
    { "name": "Recent additions", "count": 33 },
    { "name": "Long-owned",       "count": 56 }
  ],
  "recent_additions_ratio": 37,
  "session_count": 22,
  "avg_session_mins": 35,
  "longest_session_mins": 112,
  "longest_session_day": "Saturday",
  "longest_session_part": "Evening",
  "days_listened": 19,
  "total_days": 31,
  "summary": "You listened to 347 minutes of music from 12 artists across 22 sessions. Your top artist was Radiohead.",
  "top_artists": [
    { "name": "Radiohead",  "count": 23, "image_url": "https://lastfm.freetls.fastly.net/i/u/..." },
    { "name": "Portishead", "count": 18, "image_url": "rest/getCoverArt.view?id=ar-abc123" }
  ],
  "top_tracks": [
    { "track_name": "Exit Music (For a Film)", "artist": "Radiohead",  "count": 5 },
    { "track_name": "Sour Times",              "artist": "Portishead", "count": 4 }
  ],
  "top_albums": [
    { "name": "OK Computer", "count": 12 },
    { "name": "Dummy",       "count": 9  }
  ],
  "top_genres": [
    { "name": "Alternative Rock", "count": 34 },
    { "name": "Trip Hop",         "count": 21 }
  ],
  "mood_breakdown": [
    { "name": "Chill",      "count": 24 },
    { "name": "Melancholy", "count": 18 },
    { "name": "Energetic",  "count": 11 }
  ],
  "obsession": {
    "track_name": "Exit Music (For a Film)",
    "artist": "Radiohead",
    "play_count": 5
  }
}
```

### Handling image URLs

The `image_url` field on artist objects may be either:
- An **absolute URL** (Last.fm CDN) — use as-is
- A **relative Navidrome path** (e.g. `rest/getCoverArt.view?id=ar-abc123`) — prepend the server base URL and append Subsonic auth parameters

Always check which type you have before constructing the final URL.

### Handling missing fields

All fields except `period`, `total_minutes`, and `summary` are optional (`omitempty` in Go). Older snapshots or users with limited listening data may be missing any of the optional arrays or metrics. **Always handle absent fields gracefully** — treat a missing array as empty and a missing integer as zero or unknown.

### Schema versioning

There is no explicit schema version field in the snapshot. New additive fields are always `omitempty` and will simply be absent in snapshots generated by older plugin versions. Clients should use feature-detection (check if a field is present) rather than version-gating. Breaking changes are not planned, but if they become necessary the payload will include a top-level `schema_version` integer.

---

## JSON Field Reference

### Snapshot object

| Field | Type | Required | Description |
|---|---|---|---|
| `period` | string | ✓ | Period key (e.g. `"2026-05"`, `"2026"`, `"2026-W21"`) |
| `total_minutes` | int | ✓ | Total listening minutes in the period |
| `summary` | string | ✓ | Human-readable narrative summary |
| `total_plays` | int | | Total scrobbled play count |
| `unique_artists` | int | | Number of distinct artists played |
| `unique_tracks` | int | | Number of distinct tracks played |
| `unique_albums` | int | | Number of distinct albums played |
| `daily_avg_minutes` | int | | Average minutes listened per day |
| `peak_day` | string | | Day of the week with the most plays (e.g. `"Saturday"`) |
| `time_of_day` | string | | Favourite listening time: `"Morning"`, `"Afternoon"`, `"Evening"`, or `"Night"` |
| `listening_streak` | int | | Longest consecutive days with at least one play |
| `days_listened` | int | | Number of distinct days with at least one play |
| `total_days` | int | | Total days in the period |
| `weekday_weekend_breakdown` | array | | Play counts split into `"Weekday"` and `"Weekend"` |
| `daypart_breakdown` | array | | Play counts per daypart: Morning, Afternoon, Evening, Night |
| `hourly_breakdown` | array | | Play counts per hour in `"HH:00"` format (only hours with plays are included) |
| `variety_score` | int | | 0–100 breadth score: higher = more varied listening |
| `repeat_ratio` | int | | Percentage of plays that were repeats of tracks already heard in the period |
| `artist_concentration` | int | | Percentage of plays from the single top artist |
| `album_concentration` | int | | Percentage of plays from the single top album |
| `genre_concentration` | int | | Percentage of plays from the top genre |
| `library_recency_breakdown` | array | | Play counts split into `"Recent additions"` and `"Long-owned"` |
| `recent_additions_ratio` | int | | Percentage of plays from tracks added to the library in the last 90 days |
| `session_count` | int | | Number of distinct listening sessions (30-min gap threshold) |
| `avg_session_mins` | int | | Average session length in minutes |
| `longest_session_mins` | int | | Length of the longest session in minutes |
| `longest_session_day` | string | | Day of the week the longest session fell on |
| `longest_session_part` | string | | Time of day the longest session fell in (Morning/Afternoon/Evening/Night) |
| `top_artists` | array | | Ranked list of `{ name, count, image_url? }` objects |
| `top_tracks` | array | | Ranked list of `{ track_name, artist, count }` objects |
| `top_albums` | array | | Ranked list of `{ name, count }` objects |
| `top_genres` | array | | Ranked list of `{ name, count }` objects |
| `mood_breakdown` | array | | Play counts per mood name (only present when mood playlists exist) |
| `obsession` | object | | `{ track_name, artist, play_count }` for the most-repeated track |

### RankedItem object (used in most arrays)

| Field | Type | Description |
|---|---|---|
| `name` | string | Label (day name, genre name, mood name, hour string, etc.) |
| `count` | int | Play count or raw count for this item |
| `image_url` | string | Artist image URL (only present on `top_artists` items) |

### Obsession object

| Field | Type | Description |
|---|---|---|
| `track_name` | string | Track title |
| `artist` | string | Artist name |
| `play_count` | int | Number of times played in the period |

---

## Troubleshooting

**Pulse screen shows "Collecting Data" or similar**
The snapshot doesn't have enough data yet, or the plugin hasn't completed its first run. Play some music and wait 5–10 minutes. Enable Demo Mode to verify the client display is working while you accumulate real history.

**No config panel visible in plugin settings**
Some Navidrome builds do not display the config UI for all plugin types. The plugin works with its defaults (Monthly and Yearly enabled, UTC timezone). Demo Mode can still be triggered if you can edit the config manually via the Navidrome API.

**Scrobbles are not being recorded**
- Confirm your music player has scrobbling enabled and is pointed at the correct Navidrome server
- Check Navidrome logs for `Pulse:` log lines — if absent, the player is not submitting scrobbles
- Verify the plugin status in Settings → Plugins shows *Loaded* (not *Error*)

**Artist artwork is not appearing**
Artwork requires either a Last.fm API key configured in Navidrome (for external CDN images) or locally stored album/artist cover art. If neither is available the client should show a placeholder. Artwork is fetched and cached on the first scheduler run after a new artist is scrobbled.

**Genres are not appearing**
Genres are read from your Navidrome track metadata tags. If your library has no genre tags, no genres will appear. Genre data is fetched progressively — it may take several scheduler runs to cover all tracks in a long play history.

**Mood breakdown is not appearing**
Mood breakdown requires playlists named **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** (case-insensitive) to exist in your Navidrome library with at least some tracks in them. Install the [Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin) to create and maintain these automatically, or create them manually. After the playlists exist, wait up to 5 minutes for the next scheduler run.

**Session count is zero or missing**
Session detection requires at least two play log entries in the period. With fewer than two plays Pulse cannot determine session boundaries and omits the session fields.

**The Pulse-Data playlist is cluttering my library**
This is expected — Pulse stores its data in a regular Navidrome playlist and it will appear alongside your other playlists. Do not delete it; Pulse will recreate it on the next scheduler run. Clients that support hidden system playlists (such as Cirque) can filter it out of the normal playlist view.

**I uploaded the plugin as a different filename and now I have two plugins**
Navidrome uses the filename as the plugin ID. If you uploaded `pulse-v2.ndp` it created a separate plugin with its own empty KV store. Delete the old one, upload as `pulse.ndp`, and reconfigure. The new plugin's KV store will be empty but plays will start accumulating immediately.

---

## Permissions Used

| Permission | Why |
|---|---|
| `kvstore` | Store play logs, genre cache, artwork cache, and generated snapshots persistently between scheduler runs |
| `users` | Identify the admin user for Subsonic API calls |
| `subsonicapi` | Fetch track genres and artist artwork; create and update the Pulse-Data playlist |
| `scheduler` | Run every 5 minutes to generate updated snapshots |
| `config` | Read the configured username, UTC offset, and period toggle settings |

---

## Building from Source

Requires [TinyGo](https://tinygo.org) 0.34 or later.

```bash
cd pulse-plugin

# Compile the WASM module
tinygo build -opt=2 -scheduler=none -no-debug \
  -o plugin.wasm -target wasip1 -buildmode=c-shared .

# Package into an .ndp file (standard zip)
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

> **Note on WASM imports:** Navidrome's plugin runtime only exposes a specific set of host functions. The plugin must not reference `http_send` or any other non-exported host function — even if the code path referencing it is never reached at runtime, TinyGo will declare the import at the WASM module level and Navidrome will refuse to load the plugin. All external data fetching must go through the permitted `subsonicapi` permission.

---

## Roadmap

- Per-user payloads (currently the snapshot is written for a single configured user)
- Hiding the Pulse-Data playlist from standard library views at the plugin level

---

## License

MIT
