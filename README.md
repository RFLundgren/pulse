# Pulse for Navidrome

Pulse is a Navidrome plugin that records your listening history and generates rich, Spotify Wrapped-style recaps for weekly, monthly, and yearly periods. It tracks top artists, tracks, albums, and genres; mood and tag breakdowns; listening streaks; peak days and times; weekday vs weekend splits; hourly patterns; session counts; diversity metrics; your track obsession; podcast listening; device and origin attribution; and artist artwork — all built from your real scrobble data with no external services required.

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
- **Mood by daypart** — which moods you gravitate toward at different times of day
- **AI Tag breakdown** — listening split across Navidrome's AI-assigned track tags with per-daypart cross-tab
- **My Tag breakdown** — listening split across your own user-defined tags with per-daypart cross-tab
- **Track obsession** — the one song you couldn't stop playing
- **Listening habits** — peak day of the week, favourite time of day (Morning / Afternoon / Evening / Night), weekday vs weekend split, time-of-day breakdown by daypart, and hourly listening patterns across all 24 hours
- **Listening streak** — longest consecutive days with at least one play
- **Session detection** — number of distinct listening sessions (30-minute gap threshold), average session length, and your longest session including what day and time it fell on
- **Days listened** — how many days in the period had at least one play vs total days
- **Quick stats** — total plays, unique artists, unique tracks, unique albums, daily average minutes
- **Diversity metrics** — variety score (0–100), repeat ratio, and artist/album/genre concentration signals
- **Library recency** — how your plays split between recent additions and long-owned tracks
- **Podcast tracking** — episode count, total podcast minutes, top channels, podcast listening by time of day, and podcast listening by player app
- **Source attribution** — device-type breakdown (phone, tablet, Auto, TV, desktop), play origin breakdown (album, playlist, queue, search), and streaming-vs-downloaded breakdown — requires a client that sends `nd_source`, `origin`, and `playback_mode` query parameters on scrobble requests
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

**Pulse data is currently only visible in [Cirque](https://github.com/RFLundgren/Cirque_Release)**, an Android music app for Navidrome built specifically to read and render this format.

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
| **Navidrome Username** | Leave blank to give every user with listening history their own Pulse: each user gets a private `Pulse-Data` playlist and sees their own recap in Cirque. Set a username to build Pulse for that one user only. Also used to attribute scrobbles if automatic detection fails. The plugin can only act for users it is allowed to use in its Navidrome plugin settings. | all users |
| **Time Zone** | Your IANA time zone name, e.g. `Australia/Sydney`, `Europe/London`, `America/New_York`. Peak day, time-of-day, hourly breakdowns and the week/month/year boundaries all follow it, including daylight saving. Takes priority over UTC Offset. | blank |
| **UTC Offset (hours)** | Fallback when Time Zone is blank: a fixed offset that does not follow daylight saving. Examples: `10` for UTC+10, `-5` for UTC-5, `5.5` for UTC+5:30. If both are blank, plays are bucketed in UTC, so daytime listening in places far from UTC shows up as "Night". | UTC |
| **Weekly Snapshots** | Generate a snapshot for each of the last 12 ISO weeks | Off |
| **Monthly Snapshots** | Generate a snapshot for each of the last 6 calendar months | On |
| **Yearly Snapshots** | Generate a snapshot for each of the last 3 calendar years | On |
| **Write Demo Data** | Replace real snapshots with realistic fake data so you can preview the display before you have listening history | Off |
| **Clear Play History** | Delete all stored play logs on the next scheduler run. **Turn this off again immediately after clearing.** | Off |

---

## How It Works

```
Music Player ──scrobble──► Navidrome ──► Pulse plugin
  (+ nd_source, origin,                       │
     playback_mode params)          Records play in KV store
                                    Records enhanced event (device/origin/mode)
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
                           Reads AI tags via getAllUserTags / getSongsByUserTag
                           Reads My tags via getAllMyTags / getSongsByMyTag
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

Pulse looks for playlists in your Navidrome library matching the pattern **AI [MoodName] [Mix]** (e.g. `AI Chill Mix`, `AI Happy Mix`, `AI Energetic Mix`) as well as playlists named exactly **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** (case-insensitive). It reads the track IDs from each matching playlist and cross-references them against your play history to compute a mood play count per period.

The recommended way to populate these playlists is to install the **[AI Mood Playlists Plugin](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin)**, which automatically creates and maintains `AI [Mood] Mix` playlists across your library. Alternatively, the legacy **[Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin)** creates the fixed-name playlists (Happy, Chill, etc.) — Pulse supports both formats simultaneously. You can also create and curate playlists manually. Once they exist and contain tracks, Pulse will pick them up on the next scheduler run — no additional configuration needed.

In addition to the overall `mood_breakdown`, Pulse computes `mood_by_daypart` — a cross-tab showing which moods you listened to in each time-of-day segment (Morning, Afternoon, Evening, Night).

### AI Tags and My Tags

Navidrome supports two kinds of track tags:

- **AI Tags** — tags automatically assigned to your tracks by the **[AI Auto-Tagging Plugin](https://github.com/RFLundgren/AI-auto-tagging-plugin)**. These are AI-generated descriptive labels such as sub-genres, moods, and sonic themes, stored in Navidrome's built-in tag system (`getAllUserTags` / `getSongsByUserTag` APIs).
- **My Tags** — tags you have created and assigned yourself in Navidrome (`getAllMyTags` / `getSongsByMyTag` APIs).

Pulse fetches both tag sets on each scheduler run and cross-references them against your play history, producing `ai_tag_breakdown` and `my_tag_breakdown` ranked lists. Like moods, both also have per-daypart cross-tabs (`ai_tag_by_daypart`, `my_tag_by_daypart`). If the AI Auto-Tagging Plugin has not run or you have not created any personal tags, these fields will be absent.

### Podcast tracking

If your Navidrome instance has a podcast capability enabled and your client scrobbles podcast episodes, Pulse records these separately from music plays. It tracks episode count, total podcast minutes, and top podcast channels. It also computes which time of day you tend to listen to podcasts (`podcast_by_daypart`) and which player app you use for podcasts (`podcast_by_player`).

Podcast plays are **not** counted in `total_plays`, `total_minutes`, `top_artists`, or any music-specific breakdown — they are reported in their own dedicated fields.

### Source attribution

When a scrobble request includes device and context metadata, Pulse stores an enhanced event alongside the standard play log entry. On each scheduler run these enhanced events are aggregated into source attribution fields:

- **`source_breakdown`** — how plays break down by device type (phone, tablet, Auto, TV, desktop)
- **`origin_breakdown`** — how plays break down by where playback was started (album page, playlist, queue, search results, smart mix)
- **`playback_mode_breakdown`** — how plays break down between streamed and downloaded
- **`source_origin_matrix`** — a cross-tab of every source+origin combination with its play count
- **`top_source`**, **`top_origin`**, **`top_playback_mode`** — the single most common value in each dimension

Attribution data is only present when the client sends these parameters on scrobble requests. See [Source Attribution Parameters](#source-attribution-parameters) in the developer section.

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
  "source_breakdown": [
    { "name": "android_phone", "count": 61 },
    { "name": "android_auto",  "count": 28 }
  ],
  "origin_breakdown": [
    { "name": "album",    "count": 44 },
    { "name": "playlist", "count": 33 },
    { "name": "queue",    "count": 12 }
  ],
  "playback_mode_breakdown": [
    { "name": "streamed",    "count": 72 },
    { "name": "downloaded",  "count": 17 }
  ],
  "top_source": "android_phone",
  "top_origin": "album",
  "top_playback_mode": "streamed",
  "source_origin_matrix": [
    { "source": "android_phone", "origin": "album",    "count": 31 },
    { "source": "android_phone", "origin": "playlist", "count": 20 },
    { "source": "android_auto",  "origin": "album",    "count": 13 }
  ],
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
  "mood_by_daypart": [
    {
      "group": "Evening",
      "items": [
        { "name": "Chill",      "count": 15 },
        { "name": "Melancholy", "count": 10 }
      ]
    },
    {
      "group": "Morning",
      "items": [
        { "name": "Energetic", "count": 8 }
      ]
    }
  ],
  "ai_tag_breakdown": [
    { "name": "indie",    "count": 19 },
    { "name": "downtempo","count": 14 }
  ],
  "ai_tag_by_daypart": [
    {
      "group": "Evening",
      "items": [
        { "name": "downtempo", "count": 11 }
      ]
    }
  ],
  "my_tag_breakdown": [
    { "name": "favourites", "count": 22 },
    { "name": "rainy day",  "count": 9  }
  ],
  "my_tag_by_daypart": [
    {
      "group": "Night",
      "items": [
        { "name": "rainy day", "count": 7 }
      ]
    }
  ],
  "podcast_episodes": 8,
  "podcast_mins": 214,
  "top_podcast_channels": [
    { "name": "99% Invisible", "count": 5 },
    { "name": "Hardcore History", "count": 3 }
  ],
  "podcast_by_daypart": [
    { "name": "Morning",   "count": 5 },
    { "name": "Afternoon", "count": 3 }
  ],
  "podcast_by_player": [
    { "name": "Cirque", "count": 8 }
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

### Source attribution parameters

To populate the source attribution fields (`source_breakdown`, `origin_breakdown`, `playback_mode_breakdown`, `source_origin_matrix`, and their `top_*` companions), your client must send three additional query parameters on scrobble requests to Navidrome's `scrobble.view` endpoint:

| Parameter | Description | Valid values |
|---|---|---|
| `nd_source` | The device type making the scrobble request | `android_phone`, `android_tablet`, `android_auto`, `android_tv`, `windows_desktop` |
| `origin` | Where in the UI the playback was started | `album`, `playlist`, `smart_mix`, `queue`, `search` |
| `playback_mode` | Whether the track was streamed or played from local storage | `streamed`, `downloaded` |

Example scrobble request with all three parameters:
```
GET /rest/scrobble.view?id=TRACK_ID&time=TIMESTAMP&nd_source=android_phone&origin=album&playback_mode=streamed&...
```

Unrecognised or missing values are normalised to `"unknown"` — they will still appear in the breakdown but under the `unknown` label. Only plays with at least one non-empty attribution field are stored as enhanced events.

---

## JSON Field Reference

### Snapshot object

| Field | Type | Required | Description |
|---|---|---|---|
| `period` | string | ✓ | Period key (e.g. `"2026-05"`, `"2026"`, `"2026-W21"`) |
| `total_minutes` | int | ✓ | Total listening minutes in the period (music only, excludes podcasts) |
| `summary` | string | ✓ | Human-readable narrative summary |
| `total_plays` | int | | Total scrobbled music play count (excludes podcasts) |
| `unique_artists` | int | | Number of distinct artists played |
| `unique_tracks` | int | | Number of distinct tracks played |
| `unique_albums` | int | | Number of distinct albums played |
| `daily_avg_minutes` | int | | Average music minutes listened per day |
| `peak_day` | string | | Day of the week with the most plays (e.g. `"Saturday"`) |
| `time_of_day` | string | | Favourite listening time: `"Morning"`, `"Afternoon"`, `"Evening"`, or `"Night"` |
| `listening_streak` | int | | Longest consecutive days with at least one play |
| `days_listened` | int | | Number of distinct days with at least one play |
| `total_days` | int | | Total days in the period |
| `weekday_weekend_breakdown` | RankedItem[] | | Play counts split into `"Weekday"` and `"Weekend"` |
| `daypart_breakdown` | RankedItem[] | | Play counts per daypart: Morning, Afternoon, Evening, Night |
| `hourly_breakdown` | RankedItem[] | | Play counts per hour in `"HH:00"` format (only hours with plays are included) |
| `variety_score` | int | | 0–100 breadth score: higher = more varied listening |
| `repeat_ratio` | int | | Percentage of plays that were repeats of tracks already heard in the period |
| `artist_concentration` | int | | Percentage of plays from the single top artist |
| `album_concentration` | int | | Percentage of plays from the single top album |
| `genre_concentration` | int | | Percentage of plays from the top genre |
| `library_recency_breakdown` | RankedItem[] | | Play counts split into `"Recent additions"` and `"Long-owned"` |
| `recent_additions_ratio` | int | | Percentage of plays from tracks added to the library in the last 90 days |
| `session_count` | int | | Number of distinct listening sessions (30-min gap threshold) |
| `avg_session_mins` | int | | Average session length in minutes |
| `longest_session_mins` | int | | Length of the longest session in minutes |
| `longest_session_day` | string | | Day of the week the longest session fell on |
| `longest_session_part` | string | | Time of day the longest session fell in (Morning/Afternoon/Evening/Night) |
| `source_breakdown` | RankedItem[] | | Play counts by device type (see [Source attribution parameters](#source-attribution-parameters)) |
| `origin_breakdown` | RankedItem[] | | Play counts by playback origin (album, playlist, queue, search, smart_mix) |
| `playback_mode_breakdown` | RankedItem[] | | Play counts by playback mode (streamed, downloaded) |
| `top_source` | string | | Most common device type |
| `top_origin` | string | | Most common play origin |
| `top_playback_mode` | string | | Most common playback mode |
| `source_origin_matrix` | SourceOriginItem[] | | Cross-tab of every source+origin combination with its play count |
| `top_artists` | TopArtist[] | | Ranked list of artists with play count and artwork |
| `top_tracks` | RankedTrack[] | | Ranked list of tracks with track name, artist, and play count |
| `top_albums` | RankedItem[] | | Ranked list of albums by play count |
| `top_genres` | RankedItem[] | | Ranked list of genres by play count |
| `mood_breakdown` | RankedItem[] | | Play counts per mood name (only present when mood playlists exist) |
| `mood_by_daypart` | GroupedRankedItems[] | | Per-daypart cross-tab of mood plays |
| `ai_tag_breakdown` | RankedItem[] | | Play counts per Navidrome AI tag (top 15) |
| `ai_tag_by_daypart` | GroupedRankedItems[] | | Per-daypart cross-tab of AI tag plays |
| `my_tag_breakdown` | RankedItem[] | | Play counts per user-defined tag (top 10) |
| `my_tag_by_daypart` | GroupedRankedItems[] | | Per-daypart cross-tab of user-tag plays |
| `podcast_episodes` | int | | Number of podcast episodes played in the period |
| `podcast_mins` | int | | Total podcast listening minutes in the period |
| `top_podcast_channels` | RankedItem[] | | Ranked list of podcast channels by episode count |
| `podcast_by_daypart` | RankedItem[] | | Podcast episode counts per daypart (Morning/Afternoon/Evening/Night) |
| `podcast_by_player` | RankedItem[] | | Podcast episode counts per client app name |
| `obsession` | ObsessionStat | | The most-repeated track in the period |

### RankedItem object

Used in most array fields — genre lists, mood breakdowns, daypart breakdowns, tag breakdowns, podcast fields, and more.

| Field | Type | Description |
|---|---|---|
| `name` | string | Label (day name, genre name, mood name, hour string, tag name, etc.) |
| `count` | int | Play count or raw count for this item |

### TopArtist object

Used in `top_artists`. Extends RankedItem with an optional artwork URL.

| Field | Type | Description |
|---|---|---|
| `name` | string | Artist name |
| `count` | int | Play count |
| `image_url` | string | Artist image URL (absolute Last.fm CDN URL or relative Navidrome cover art path) |

### RankedTrack object

Used in `top_tracks`.

| Field | Type | Description |
|---|---|---|
| `track_name` | string | Track title |
| `artist` | string | Artist name |
| `count` | int | Play count |

### ObsessionStat object

Used in `obsession`.

| Field | Type | Description |
|---|---|---|
| `track_name` | string | Track title |
| `artist` | string | Artist name |
| `play_count` | int | Number of times played in the period |

### SourceOriginItem object

Used in `source_origin_matrix`. Each entry represents one unique source+origin combination.

| Field | Type | Description |
|---|---|---|
| `source` | string | Device type (e.g. `"android_phone"`, `"android_auto"`) |
| `origin` | string | Play origin (e.g. `"album"`, `"playlist"`) |
| `count` | int | Play count for this combination |

### GroupedRankedItems object

Used in `mood_by_daypart`, `ai_tag_by_daypart`, and `my_tag_by_daypart`. Each entry groups the ranked items for one daypart.

| Field | Type | Description |
|---|---|---|
| `group` | string | Daypart name: `"Morning"`, `"Afternoon"`, `"Evening"`, or `"Night"` |
| `items` | RankedItem[] | Ranked items within this daypart (top 5 per group) |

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
Mood breakdown requires playlists matching the `AI [Mood] Mix` pattern or named **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** to exist in your Navidrome library with at least some tracks in them. Install the [AI Mood Playlists Plugin](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin) (recommended) or the legacy [Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin) to create and maintain these automatically, or curate playlists manually. After the playlists exist, wait up to 5 minutes for the next scheduler run.

**AI tag or My tag breakdown is not appearing**
AI tags are populated by the [AI Auto-Tagging Plugin](https://github.com/RFLundgren/AI-auto-tagging-plugin). If it has not run against your library, `ai_tag_breakdown` will be absent. My tags require you to have created at least one personal tag in Navidrome. If neither exists, these fields will simply be absent.

**Source attribution is all "unknown"**
The `origin` and `playback_mode` parameters must be sent explicitly by the client. If your client only sends `nd_source`, the other dimensions will show `"unknown"`. No source attribution appears at all if the client sends no attribution parameters.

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
| `subsonicapi` | Fetch track genres, artist artwork, AI/user tags; create and update the Pulse-Data playlist |
| `scheduler` | Run every 5 minutes to generate updated snapshots |
| `config` | Read the configured username, time zone / UTC offset, and period toggle settings |

---

## Building from Source

Requires [TinyGo](https://tinygo.org) 0.34 or later.

The Makefile handles both compilation and packaging:

```bash
cd pulse-plugin
make
```

This produces `plugin.wasm` and `pulse.ndp`. To build only the WASM module without packaging:

```bash
cd pulse-plugin
make build
```

**Both flags are required** — `-buildmode=c-shared` exports the `_initialize` entry point that Navidrome's plugin runtime uses to initialise the WASM reactor, and `-scheduler=none` eliminates the goroutine scheduler so that initialisation completes synchronously. Omitting either flag will cause the plugin to panic on load.

On Windows without make, the equivalent PowerShell commands are:

```powershell
& "C:\tinygo\bin\tinygo.exe" build -o plugin.wasm -target wasip1 -buildmode=c-shared -scheduler=none .
```

```powershell
$z = [System.IO.Compression.ZipFile]::Open("pulse.ndp", "Create")
[System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($z, "pulse-plugin\plugin.wasm", "plugin.wasm") | Out-Null
[System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($z, "pulse-plugin\manifest.json", "manifest.json") | Out-Null
$z.Dispose()
```

> **Note on WASM imports:** Navidrome's plugin runtime only exposes a specific set of host functions. The plugin must not reference `http_send` or any other non-exported host function — even if the code path referencing it is never reached at runtime, TinyGo will declare the import at the WASM module level and Navidrome will refuse to load the plugin. All external data fetching must go through the permitted `subsonicapi` permission.

---

## Roadmap

- Per-user payloads (currently the snapshot is written for a single configured user)
- Hiding the Pulse-Data playlist from standard library views at the plugin level

---

## License

MIT
