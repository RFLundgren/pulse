# Pulse for Navidrome

**Your listening, wrapped — all year round, on your own server.**

Pulse is a Navidrome plugin that quietly watches what you play and turns it into rich, Spotify Wrapped-style recaps for any week, month or year. Top artists, tracks, albums and genres. The moods and tags you gravitate to. When you listen, how you listen, and which device you listen on. Your longest session, your longest streak, the one song you couldn't stop playing — even your listening *persona*. Podcasts get their own episode-by-episode story too.

Everything is built from your real scrobbles, **inside Navidrome's plugin sandbox**: no accounts, no cloud, no external services, nothing leaves your server. And with **per-user Pulse**, everyone on your server gets their own private recap.

> 🎧 **See it in action:** Pulse data is rendered by **[Cirque for Android](https://github.com/RFLundgren/Cirque_Release)** and **[Cirque Desktop for Windows](https://github.com/RFLundgren/Cirque-Desktop)** as swipeable story cards, a full overview dashboard and shareable recap images.

---

## Table of Contents

- [Highlights](#highlights)
- [What Pulse Does NOT Do](#what-pulse-does-not-do)
- [Currently Supported Clients](#currently-supported-clients)
- [Requirements](#requirements)
- [Installation](#installation)
- [Your First Ten Minutes](#your-first-ten-minutes)
- [Configuration](#configuration)
- [How It Works](#how-it-works)
- [Deep Dives](#deep-dives)
  - [Per-user Pulse](#per-user-pulse)
  - [Time zones and periods](#time-zones-and-periods)
  - [Your listening persona](#your-listening-persona)
  - [The scores explained](#the-scores-explained)
  - [Track metadata enrichment](#track-metadata-enrichment)
  - [Session detection](#session-detection)
  - [Mood breakdown](#mood-breakdown)
  - [AI Tags and My Tags](#ai-tags-and-my-tags)
  - [Podcast tracking](#podcast-tracking)
  - [Source attribution](#source-attribution)
  - [Artist artwork](#artist-artwork)
  - [Reliability and performance](#reliability-and-performance)
- [Demo Mode](#demo-mode)
- [Clearing Your History](#clearing-your-history)
- [For Developers — Adding Pulse Support](#for-developers--adding-pulse-support)
- [JSON Field Reference](#json-field-reference)
- [Troubleshooting](#troubleshooting)
- [Permissions Used](#permissions-used)
- [Building from Source](#building-from-source)
- [Release History](#release-history)
- [Roadmap](#roadmap)
- [License](#license)

---

## Highlights

### 🏆 The recap everyone wants

- **Weekly, monthly and yearly recaps** — any combination: the last 12 ISO weeks, last 6 months and last 3 years
- **Top artists** (with artwork), **top tracks**, **top albums** and **top genres**, ranked by real play counts
- **Track obsession** — the one song you couldn't stop playing
- **A narrative summary** for every period, written from your numbers

### 🧬 Who you are as a listener

- **Listening persona** — a headline like *"Deep Purple Explorer"*: your top artist of the period fused with a style (Explorer, Enthusiast or Loyalist) derived from how adventurous your listening was
- **Variety score (0–100)** — one number for how broad or narrow your taste was, built from repeat ratio and artist, album and genre concentration
- **Library recency** — how much of your listening was new additions versus long-owned favourites

### 🕒 When you listen — in *your* time

- **Peak day, favourite time of day** (Morning / Afternoon / Evening / Night), weekday vs weekend split and a full **24-hour listening histogram**
- **Real time zone support** — set `Australia/Sydney`, `Europe/London`, `America/New_York`… and every bucket follows your local clock, **including daylight saving**
- **Local-midnight periods** — a Monday-morning play lands in *your* Monday, not the previous UTC week
- **Listening streaks, days listened and sessions** — number of sessions, average length, and your longest session including the day and time of day it happened

### 🎼 What you listen to

- **Mood breakdown** and **mood-by-daypart** — do you chill in the evening and train in the morning?
- **AI Tag breakdown** and **My Tag breakdown**, each with a per-daypart cross-tab
- **Quick stats** — plays, minutes, unique artists, tracks and albums, daily average

### 🎙️ Podcasts, episode by episode

- Episode count, listening minutes and top channels
- **The actual episodes you listened to** — title, channel and date, newest first
- When you listen to podcasts (time-of-day) and on which player app
- Counted separately, so podcasts never skew your music stats

### 📱 Where and how you listen

- **Device breakdown** — phone, tablet, Android Auto, Android TV, Windows desktop
- **Origin breakdown** — album, artist, playlist, search, smart mix, radio, queue, library, folders or downloads
- **Streamed vs downloaded** — and a **source × origin matrix** to spot patterns such as *"Windows Desktop → radio"*
- Unrecorded plays are tucked away at the bottom of the list, so they never hide what *was* recorded

### 👥 Built for the whole household

- **Per-user Pulse** — every user with listening history gets their own snapshot in their own private playlist; each person sees only their own recap in Cirque

### 🛡️ Built to be dependable

- **Runs inside the clock** — tag and metadata lookups are cached and time-budgeted so a run always finishes inside Navidrome's 5-minute plugin limit, however big your library gets
- **Self-healing** — if the `Pulse-Data` playlist is deleted or its id goes stale, Pulse notices and recreates it automatically
- **Zero external services**, **demo mode** for previewing, and a one-switch **history reset**

---

## What Pulse Does NOT Do

It is just as important to understand what Pulse cannot do given the constraints of the Navidrome plugin system:

- **No audio analysis.** Pulse has no access to your audio files. Mood detection is based on playlist membership, not audio features. Genre data comes from your track metadata tags, not from any analysis engine.
- **No external API calls.** Navidrome's WASM plugin runtime does not expose an HTTP send capability. Pulse cannot reach out to Last.fm, MusicBrainz, or any other external service directly. Artist artwork comes from `getArtistInfo2` which Navidrome itself proxies via its own configured Last.fm key.
- **No real-time updates.** The snapshot is regenerated on a 5-minute scheduler tick. There is no live listening view or push notification.
- **No cross-user aggregation.** Each user's Pulse describes only that user. There is no server-wide, household or social listening view, and one user can never see another's recap.
- **No playback control.** Pulse is purely a statistics and reporting plugin.
- **No data export beyond JSON.** Each snapshot lives in the comment field of that user's `Pulse-Data` playlist. There is no CSV export, no webhook, and no database outside the Navidrome KV store.
- **No historical replay.** Pulse can only see plays that happened after the plugin was installed. It cannot import historical data from Last.fm or other services, and plays recorded before a client started sending device/origin/mode details stay "unknown" for good.

---

## Currently Supported Clients

Pulse data is rendered by the **Cirque** apps, which are built specifically to read and display this format:

| Client | Platform | Pulse experience |
|---|---|---|
| **[Cirque](https://github.com/RFLundgren/Cirque_Release)** | Android phone, tablet and TV | Overview dashboard, swipeable Story mode (including a dedicated Podcast page), shareable recap images |
| **[Cirque Desktop](https://github.com/RFLundgren/Cirque-Desktop)** | Windows | Overview dashboard, Story mode with auto-play reel, social share cards |

Other Subsonic clients (Symfonium, Finamp, DSub, Substreamer, etc.) will see the `Pulse-Data` playlist in their library but treat it as a normal empty playlist — they have no knowledge of the JSON payload stored in the comment field.

If you build Pulse support into another app, please open an issue or PR and we will list it here. The JSON schema is documented in full below and is designed to be stable and straightforward to consume.

---

## Requirements

- **Navidrome** with plugin support (build dated 2026-03-03 or later)
- A **Subsonic-compatible music player** that submits scrobbles to Navidrome (Symfonium, Finamp, DSub, Substreamer, Cirque, etc.)
- **Cirque** (Android or Desktop) to view your stats, or a custom client you have built yourself

Some features need a little more from your setup:

| Feature | What it needs |
|---|---|
| Recaps, top lists, habits, sessions, streaks, persona | Just scrobbles — works with any scrobbling client |
| Device, origin and streamed/downloaded breakdowns | A client that sends them with each scrobble — [Cirque](https://github.com/RFLundgren/Cirque_Release) and Cirque Desktop do — **and** a server that reads them, such as [navidrome-experimental](https://github.com/RFLundgren/navidrome_experimental) |
| Podcast tracking | A server with the podcast-scrobbler capability ([navidrome-experimental](https://github.com/RFLundgren/navidrome_experimental)) |
| Downloaded (offline) podcast plays | A navidrome-experimental build that accepts podcast episodes on `scrobble.view` ([PR #39](https://github.com/RFLundgren/navidrome_experimental/pull/39)) |
| Mood breakdown | Mood playlists, e.g. from the [AI Mood Playlists Plugin](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin) |
| AI Tag breakdown | The [AI Auto-Tagging Plugin](https://github.com/RFLundgren/AI-auto-tagging-plugin) and a server exposing `getUserTags` |
| My Tag breakdown | A server with My Tags ([navidrome-experimental](https://github.com/RFLundgren/navidrome_experimental)) and some tracks you have tagged |
| Per-user Pulse | The extra users must be allowed in Pulse's **Users** setting in Navidrome's plugin settings |

Anything a feature needs but doesn't find is simply omitted from the snapshot — nothing breaks.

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

> **Upgrading?** Replace the file the same way, **restart Navidrome**, then check the version shown on the Pulse settings page. Navidrome can keep showing the old version until it is restarted.

### 3. Configure

Click the settings icon next to Pulse and set your options (see [Configuration](#configuration) below). **Set your Time Zone** — it is the single biggest thing that makes your peak times and daily buckets accurate.

### 4. Allow your users

If you want [per-user Pulse](#per-user-pulse), make sure every user who should get a recap is allowed to use the plugin in its Navidrome plugin settings.

### 5. Start scrobbling

Play music through any Subsonic-compatible app with scrobbling enabled. Pulse logs each completed track automatically. The scheduler runs every 5 minutes and writes an updated snapshot to each user's `Pulse-Data` playlist.

---

## Your First Ten Minutes

1. **Install and restart** Navidrome, then confirm Pulse shows as *Loaded* at the version you expect.
2. **Set your Time Zone** (for example `Australia/Sydney`) and save.
3. **Turn on the periods you want** — Monthly and Yearly are on by default; switch Weekly on for the freshest view.
4. **Play a few tracks** in Cirque or any scrobbling app. A play is recorded once you have listened to a good part of the track.
5. **Wait about five minutes** for the next scheduler tick.
6. **Check the log** to see Pulse at work — you should see lines like:
   ```
   Pulse: building Pulse for 1 user(s): alice
   Pulse: bucketing plays in time zone Australia/Sydney
   Pulse: snapshot written for alice to playlist 3wqHSj0xTFrzf6zZ496nHZ
   ```
7. **Open Pulse in Cirque.** Want to see it before you have history? Use [Demo Mode](#demo-mode).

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

> **One time zone for everyone.** The Time Zone setting applies to every user on the server. Per-user time zones are on the [roadmap](#roadmap).

---

## How It Works

```
Music Player ──scrobble──► Navidrome ──► Pulse plugin
  (+ nd_source, origin,                       │
     playbackMode params)           Records the play in the KV store
                                    Records an "enhanced event" (device/origin/mode)
                                               │
                                   Scheduler fires every 5 min
                                               │
                         For every user with listening history ─────────┐
                                               │                        │
                    Shared, cached lookups (done once per run):         │
                      • track genre + library-added date (getSong)      │
                      • artist artwork (getArtistInfo2)                 │
                      • mood playlists (getPlaylists / getPlaylist)     │
                      • AI tags for the tracks that were played         │
                        (getUserTags, one light call per track)         │
                                               │                        │
                    Per user:                                           │
                      • My Tags (getAllMyTags / getSongsByMyTag)        │
                      • bucket plays by local time zone                 │
                      • detect sessions (30-minute gap)                 │
                      • compute weekly / monthly / yearly snapshots     │
                                               │                        │
                    Writes the JSON into THAT USER'S own "Pulse-Data"   │
                    playlist comment (created and updated as the user) ◄┘
                                               │
                    Cirque (or any client) reads it via the Subsonic
                    getPlaylist API as the logged-in user
```

### The Pulse-Data playlist

Pulse creates a playlist named **Pulse-Data** for each user it builds a recap for. The playlist's comment field holds that user's full JSON payload. It is a read-only data channel — Pulse manages it automatically. Do not delete it; it will be recreated on the next scheduler run. Playlists are private to their owner, so each user sees only their own.

---

## Deep Dives

### Per-user Pulse

Every user who has listening history gets their **own** Pulse:

- Each user's snapshot is built from **only their own plays** — nothing is mixed between users.
- It is written to **their own** `Pulse-Data` playlist, created and updated *as that user* through Navidrome's Subsonic API. Cirque finds the playlist by name in the logged-in user's playlist list, so it automatically shows the right recap with no client-side configuration.
- If you already used Pulse before this existed, your existing `Pulse-Data` playlist is reused — nothing is duplicated and nothing is lost.
- Set **Navidrome Username** to restrict Pulse to a single user; leave it blank for everyone.
- The plugin can only act for users it has been **allowed** to use in its Navidrome plugin settings. If a user's snapshot fails with `not authorized for this plugin`, add them there.
- The Weekly / Monthly / Yearly toggles and the Time Zone apply to all users alike.
- Mood playlists and AI tags are generated server-wide by their plugins, so they are read once and shared; **My Tags are per user.**

### Time zones and periods

Pulse buckets every play by *your* clock:

| Daypart | Hours (local) |
|---|---|
| **Morning** | 05:00 – 11:59 |
| **Afternoon** | 12:00 – 16:59 |
| **Evening** | 17:00 – 21:59 |
| **Night** | 22:00 – 04:59 |

- Set **Time Zone** to an IANA name (`Australia/Sydney`, `Europe/London`, `America/New_York`…). The full time zone database is **built into the plugin**, so it works inside Navidrome's sandbox and **follows daylight saving automatically**.
- If Time Zone is blank, the fixed **UTC Offset** is used; if that is blank too, everything is bucketed in UTC.
- **Periods start at local midnight.** Weeks are ISO weeks (Monday to Sunday), months are calendar months and years are calendar years — all in your time zone.
- An unrecognised time zone name is logged as a warning and Pulse falls back to the UTC offset.

> 💡 **If your peak time says "Night" but you mostly listen during the day,** the time zone is almost certainly unset — plays are being counted in UTC.

### Your listening persona

Every snapshot includes a **persona**: a discovery score and a headline style.

- **`discovery_score`** is the period's [variety score](#the-scores-explained) (0–100).
- **`style`** is your **top artist of the period + a descriptor**:

| Variety score | Descriptor | Meaning |
|---|---|---|
| 70 or higher | **Explorer** | A broad, adventurous stretch of listening |
| 36 – 69 | **Enthusiast** | A balance of favourites and fresh sounds |
| 35 or lower | **Loyalist** | A tight rotation of trusted favourites |

So a period dominated by Deep Purple with a wide-ranging variety score becomes **"Deep Purple Explorer"**. The persona is recomputed for every weekly, monthly and yearly snapshot.

### The scores explained

| Metric | How it is calculated |
|---|---|
| **Variety score** | `100 − (0.4 × repeat ratio + 0.3 × artist concentration + 0.2 × album concentration + 0.1 × genre concentration)`, clamped to 0–100. Higher means broader listening. |
| **Repeat ratio** | Share of plays that were repeats: `(plays − unique tracks) ÷ plays`. |
| **Artist / album concentration** | Share of all plays that came from the single top artist / top album. |
| **Genre concentration** | Share of genre-tagged plays that came from the top genre. |
| **Recent additions ratio** | Share of plays from tracks added within the recency window — 30 days for weekly, 90 for monthly, 365 for yearly snapshots. |
| **Listening streak** | The longest run of consecutive *local* days with at least one play. |
| **Obsession** | The most-played track in the period, shown once it has been played at least 3 times. |

### Track metadata enrichment

On each scheduler run Pulse calls `getSong` for any track it has not seen before to retrieve its genre and library-added timestamp. Results are cached in the KV store, so after the initial warmup period each subsequent run costs zero extra API calls for known tracks.

### Session detection

Pulse groups your play log entries into listening sessions using a **30-minute inactivity gap**. If two consecutive plays (ordered by timestamp) are more than 30 minutes apart, that marks the boundary between sessions. From those sessions it computes: total session count, average session length in minutes, and the longest session (including the day of the week and time of day it occurred).

### Mood breakdown

Pulse looks for playlists in your Navidrome library matching the pattern **AI [MoodName] [Mix]** (e.g. `AI Chill Mix`, `AI Happy Mix`, `AI Energetic Mix`) as well as playlists named exactly **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** (case-insensitive). It reads the track IDs from each matching playlist and cross-references them against your play history to compute a mood play count per period.

The recommended way to populate these playlists is to install the **[AI Mood Playlists Plugin](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin)**, which automatically creates and maintains `AI [Mood] Mix` playlists across your library. Alternatively, the legacy **[Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin)** creates the fixed-name playlists (Happy, Chill, etc.) — Pulse supports both formats simultaneously. You can also create and curate playlists manually. Once they exist and contain tracks, Pulse will pick them up on the next scheduler run — no additional configuration needed.

In addition to the overall `mood_breakdown`, Pulse computes `mood_by_daypart` — a cross-tab showing which moods you listened to in each time-of-day segment (Morning, Afternoon, Evening, Night).

Each run logs how many playlists it could see and how many looked like mood playlists, which makes a missing mood breakdown easy to diagnose:

```
Pulse: 38 playlists visible, 0 look like mood playlists, 0 have tracks
```

### AI Tags and My Tags

Navidrome supports two kinds of track tags:

- **AI Tags** — tags automatically assigned to your tracks by the **[AI Auto-Tagging Plugin](https://github.com/RFLundgren/AI-auto-tagging-plugin)**. These are AI-generated descriptive labels such as sub-genres, moods, and sonic themes, stored in Navidrome's built-in tag system.
- **My Tags** — tags you have created and assigned yourself in Navidrome.

Pulse cross-references both against your play history, producing `ai_tag_breakdown` and `my_tag_breakdown` ranked lists. Like moods, both also have per-daypart cross-tabs (`ai_tag_by_daypart`, `my_tag_by_daypart`). If the AI Auto-Tagging Plugin has not run or you have not created any personal tags, these fields will be absent.

**How AI tags are gathered (built for large libraries):** rather than downloading every song for every tag, Pulse asks the server for the tags on **each track you actually played** (`getUserTags` — a tiny call that returns tag names only). Results are cached per track for 24 hours, so after the first pass most runs make no tag calls at all. A run spends at most 150 seconds on tags; anything not reached is simply finished on the next run. A 567-track history is looked up in about a second.

My Tags are read per user with `getAllMyTags` and `getSongsByMyTag`.

### Podcast tracking

If your Navidrome server has the podcast-scrobbler capability enabled and your client plays podcast episodes through it, Pulse records them separately from music plays. For every period it reports:

- `podcast_episodes` — the number of **distinct episodes** you listened to (a replayed episode counts once)
- `podcast_mins` — total podcast listening minutes
- `top_podcast_channels` — your most-listened channels
- `podcast_by_daypart` — when you listen to podcasts, in your local time
- `podcast_by_player` — which app you use for podcasts
- **`podcast_episode_details`** — *what you actually listened to*: up to 25 episodes, newest first, each with its **title**, **channel** and **date**

Podcast plays are **not** counted in `total_plays`, `total_minutes`, `top_artists`, or any music-specific breakdown — they are reported in their own dedicated fields.

> 📥 **Downloaded episodes.** An episode you downloaded and played offline never streams from the server, so it can only be counted if your client reports it afterwards (Cirque queues and submits it once you are back online) **and** your server accepts podcast episodes on `scrobble.view`. That support is in [navidrome-experimental PR #39](https://github.com/RFLundgren/navidrome_experimental/pull/39).

### Source attribution

When a scrobble request includes device and context metadata, Pulse stores an enhanced event alongside the standard play log entry. On each scheduler run these enhanced events are aggregated into source attribution fields:

- **`source_breakdown`** — how plays break down by device type (phone, tablet, Auto, TV, desktop)
- **`origin_breakdown`** — how plays break down by where playback was started (album, artist, playlist, search, smart mix, radio, queue, library, folder, downloads)
- **`playback_mode_breakdown`** — how plays break down between streamed and downloaded
- **`source_origin_matrix`** — a cross-tab of every source+origin combination with its play count
- **`top_source`**, **`top_origin`**, **`top_playback_mode`** — the single most common *recorded* value in each dimension

**"Unknown" never wins by default.** Plays recorded before a client started sending these details stay `unknown` forever, and could otherwise outnumber everything real. Pulse always lists `unknown` **last** in these lists — even when it has the most plays — and picks the `top_*` values from recorded entries first. `unknown` only becomes the top value when nothing else was recorded.

Attribution data is only present when the client sends these parameters on scrobble requests. See [Source Attribution Parameters](#source-attribution-parameters) in the developer section.

### Artist artwork

Pulse calls `getArtistInfo2` to retrieve the artist's image URL from Last.fm (if Navidrome is configured with a Last.fm API key). If no external image is available it falls back to Navidrome's own cover art endpoint. Artwork URLs are cached in the KV store per artist and are refreshed if the cached value is blank.

### Reliability and performance

Navidrome cancels a plugin scheduler callback after **5 minutes**, so Pulse is designed to finish well inside that window:

- **Cached lookups.** Track genres and library-added dates, artist artwork and per-track AI tags are cached in the KV store, so steady-state runs are fast and cheap.
- **Time-budgeted tags.** Tag gathering is capped at 150 seconds per run and resumes where it left off next time.
- **Self-healing playlist.** If updating a user's `Pulse-Data` playlist fails because the cached playlist no longer exists, Pulse clears the stale id, finds or recreates the playlist and retries once.
- **Isolated failures.** If one user's snapshot cannot be written, the others are unaffected and the problem is logged by name.
- **Stable ordering.** Lists use deterministic tie-breaking, so your numbers don't shuffle between runs.

What Pulse keeps in Navidrome's KV store:

| Key | What it holds |
|---|---|
| `pulse:log:<user>:<time>` | One entry per music play |
| `pulse:enhanced:<user>:<event>` | Device / origin / mode details for a play |
| `pulse:podcast:<user>:<time>:<episode>` | One entry per podcast play |
| `pulse:genre:<track>`, `pulse:created:<track>` | Cached genre and library-added date |
| `pulse:artist_img:<artist>` | Cached artist artwork URL |
| `pulse:aitags:<track>` | Cached AI tags for a played track (24-hour freshness) |
| `pulse:playlist_id:<user>` | Cached id of that user's `Pulse-Data` playlist |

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

> This removes the play logs, device/origin/mode details and podcast logs for **every user**, and the cached playlist ids. It cannot be undone: Pulse cannot rebuild its history from Navidrome. Cached genres, artwork and tags are kept.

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

> **Every user has their own `Pulse-Data` playlist.** Always read it as the *logged-in user* through their own credentials: `getPlaylists` returns only that user's own (private) playlists, so the entry named `Pulse-Data` is automatically theirs. Never share one user's playlist or credentials to show another user's recap.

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
  "podcast_episode_details": [
    { "title": "The Great Dock Strike", "channel": "99% Invisible", "date": "2026-05-28" },
    { "title": "Dan Carlin: The Celtic Holocaust", "channel": "Hardcore History", "date": "2026-05-24" }
  ],
  "persona": {
    "discovery_score": 78,
    "style": "Radiohead Explorer"
  },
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
| `origin` | Where in the UI the playback was started | `album`, `artist`, `playlist`, `smart_mix`, `queue`, `search`, `radio`, `library`, `folder`, `downloads` |
| `playbackMode` | Whether the track was streamed or played from local storage | `streamed`, `downloaded` |

Example scrobble request with all three parameters:
```
GET /rest/scrobble.view?id=TRACK_ID&time=TIMESTAMP&nd_source=android_phone&origin=album&playbackMode=streamed&...
```

> **Parameter names matter.** navidrome-experimental reads the device as `nd_source` but the other two under the bare names `origin` and `playbackMode` — a client that sends only `nd_origin` / `nd_playback_mode` will see those values dropped and every play recorded as `unknown`. Cirque Desktop sends both spellings for compatibility.

Unrecognised or missing values are normalised to `"unknown"` — they are still counted, but they are always **listed last** and never chosen as a `top_*` value while any recorded value exists. Only plays with at least one non-empty attribution field are stored as enhanced events.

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
| `time_of_day` | string | | Favourite listening time in the configured time zone: `"Morning"` (05–12), `"Afternoon"` (12–17), `"Evening"` (17–22) or `"Night"` (22–05) |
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
| `source_breakdown` | RankedItem[] | | Play counts by device type (see [Source attribution parameters](#source-attribution-parameters)). `unknown` is always last |
| `origin_breakdown` | RankedItem[] | | Play counts by playback origin (album, artist, playlist, queue, search, smart_mix, radio, library, folder, downloads). `unknown` is always last |
| `playback_mode_breakdown` | RankedItem[] | | Play counts by playback mode (streamed, downloaded). `unknown` is always last |
| `source_by_content_type` | `{group, items[]}`[] | | Which devices each kind of listening came from. One group per content type: `music` (the device counts) and `podcast` (the player that streamed each episode, since a podcast play does not report a device). A group is left out when it has nothing in it |
| `top_source` | string | | Most common recorded device type (`unknown` only if nothing was recorded) |
| `top_origin` | string | | Most common recorded play origin |
| `top_playback_mode` | string | | Most common recorded playback mode |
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
| `podcast_episodes` | int | | Number of **distinct** podcast episodes played in the period |
| `podcast_mins` | int | | Total podcast listening minutes in the period |
| `top_podcast_channels` | RankedItem[] | | Ranked list of podcast channels by episode count |
| `podcast_by_daypart` | RankedItem[] | | Podcast play counts per daypart (Morning/Afternoon/Evening/Night), in the configured time zone |
| `podcast_by_player` | RankedItem[] | | Podcast episode counts per client app name |
| `podcast_episode_details` | PodcastEpisodeDetail[] | | The individual episodes listened to, newest first, one entry per episode, up to 25 |
| `persona` | Persona | | The listening persona: a discovery score and a headline style such as `"Radiohead Explorer"` |
| `obsession` | ObsessionStat | | The most-repeated track in the period (requires at least 3 plays) |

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

### PodcastEpisodeDetail object

Used in `podcast_episode_details`. Entries are deduplicated by episode (an episode played twice appears once, with its most recent date) and sorted newest first.

| Field | Type | Description |
|---|---|---|
| `title` | string | Episode title |
| `channel` | string | Podcast channel title (omitted if unknown) |
| `date` | string | Date listened in the configured time zone, `YYYY-MM-DD` |

### Persona object

Used in `persona`. Present on every snapshot that has music plays.

| Field | Type | Description |
|---|---|---|
| `discovery_score` | int | The period's variety score, 0–100 |
| `style` | string | Top artist plus a descriptor: `Explorer` (score ≥ 70), `Enthusiast` (36–69) or `Loyalist` (≤ 35). Omitted when there is no top artist |

### GroupedRankedItems object

Used in `mood_by_daypart`, `ai_tag_by_daypart`, and `my_tag_by_daypart`. Each entry groups the ranked items for one daypart.

| Field | Type | Description |
|---|---|---|
| `group` | string | Daypart name: `"Morning"`, `"Afternoon"`, `"Evening"`, or `"Night"` |
| `items` | RankedItem[] | Ranked items within this daypart (top 5 per group) |

---

## Troubleshooting

> **Tip:** Pulse logs what it is doing. Filter the Navidrome log for `Pulse:` lines to see each run — the users it built, the time zone it used, tag and mood lookups, and every snapshot written (or the exact reason one could not be).

**Pulse screen shows "Collecting Data" or similar**
The snapshot doesn't have enough data yet, or the plugin hasn't completed its first run. Play some music and wait 5–10 minutes. Enable Demo Mode to verify the client display is working while you accumulate real history.

**My peak time says "Night" but I listen during the day**
Your time zone isn't set, so plays are being bucketed in UTC. Set **Time Zone** (e.g. `Australia/Sydney`) in the plugin settings. All periods are rebuilt from the raw play times on the next run, so your history corrects itself. The log confirms what Pulse is using: `Pulse: bucketing plays in time zone Australia/Sydney`.

**The tiles say "1 day" but I listened across two**
Days, weeks and months now follow your local midnight. If you recently set a time zone, counts can change because plays that used to straddle a UTC day boundary now fall on one local day.

**Pulse stopped updating / the log says `Scheduler callback failed ... context deadline exceeded`**
Navidrome cancels a plugin run after 5 minutes. Older versions could exceed that on libraries with many AI tags. Upgrade to v1.2.1 or later: tag lookups are cached and time-budgeted so a run always finishes. After upgrading, give it a run or two to fill the cache — the log shows `AI tags for N tracks (X fetched, Y still to fetch)`.

**No config panel visible in plugin settings**
Some Navidrome builds do not display the config UI for all plugin types. The plugin works with its defaults (Monthly and Yearly enabled, UTC time zone). Demo Mode can still be triggered if you can edit the config manually via the Navidrome API.

**Scrobbles are not being recorded**
- Confirm your music player has scrobbling enabled and is pointed at the correct Navidrome server
- Check Navidrome logs for `Pulse:` log lines — if absent, the player is not submitting scrobbles
- Verify the plugin status in Settings → Plugins shows *Loaded* (not *Error*)

**Artist artwork is not appearing**
Artwork requires either a Last.fm API key configured in Navidrome (for external CDN images) or locally stored album/artist cover art. If neither is available the client should show a placeholder. Artwork is fetched and cached on the first scheduler run after a new artist is scrobbled.

**Genres are not appearing**
Genres are read from your Navidrome track metadata tags. If your library has no genre tags, no genres will appear. Genre data is fetched progressively — it may take several scheduler runs to cover all tracks in a long play history.

**Mood breakdown is not appearing**
Mood breakdown requires playlists matching the `AI [Mood] Mix` pattern or named **Happy**, **Chill**, **Energetic**, **Melancholy**, **Party**, **Aggressive**, **Study**, **Workout**, or **Sleep** to exist in your Navidrome library with at least some tracks in them. The log line `Pulse: N playlists visible, M look like mood playlists, K have tracks` shows what Pulse found. Install the [AI Mood Playlists Plugin](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin) (recommended) or the legacy [Navidrome Mood plugin](https://github.com/RFLundgren/navidrome-mood-plugin) to create and maintain these automatically, or curate playlists manually. If you have switched your mood playlists off, the breakdown is simply absent. After the playlists exist, wait up to 5 minutes for the next scheduler run.

**AI tag or My tag breakdown is not appearing**
AI tags are populated by the [AI Auto-Tagging Plugin](https://github.com/RFLundgren/AI-auto-tagging-plugin) and read through the server's `getUserTags` endpoint (navidrome-experimental). If it has not run against your library, or you are on a server without it, `ai_tag_breakdown` will be absent. My tags require you to have created at least one personal tag in Navidrome. Only tags on tracks **you actually played** can appear. (Versions before 1.2.1 could not read either tag type at all — upgrade.)

**Source attribution is all "unknown"**
- The client must send `origin` and `playbackMode` (not just `nd_source`). If it only sends the device, origin and mode show `unknown`. Clients that send `nd_origin` / `nd_playback_mode` **only** are ignored by the server — update the client (Cirque Desktop sends both).
- Plays recorded *before* the client started sending these details stay `unknown` permanently; Pulse can't backfill them. New plays are recorded properly, and `unknown` is always ranked last, so real values take the headline as soon as they exist.
- Make sure you are on plugin v1.2.2 or later, which also recognises the `artist` and `radio` origins, and v1.5.0 or later for `library`, `folder` and `downloads`.

**One of my users has no Pulse**
Each user gets their own recap only if they have listening history and the plugin is allowed to act for them. Check the log for `building Pulse for N user(s)` and any `could not write the snapshot for <user>` line. `not authorized for this plugin` means the user needs adding to Pulse's **Users** setting in Navidrome. If **Navidrome Username** is filled in, only that user is built — clear it to build everyone.

**The numbers keep switching between users**
Versions before 1.4.0 wrote every user into the same playlist, so the last user processed won. Upgrade to 1.4.0 or later: each user now has their own playlist.

**Podcasts are missing, or a downloaded episode didn't count**
Podcast tracking needs a server with the podcast-scrobbler capability. A downloaded episode played offline only counts if your client reports it afterwards **and** the server accepts podcast episode ids on `scrobble.view` ([navidrome-experimental PR #39](https://github.com/RFLundgren/navidrome_experimental/pull/39)). The log line `Pulse: PodcastPlayed ...` appears when an episode reaches the plugin.

**Session count is zero or missing**
Session detection requires at least two play log entries in the period. With fewer than two plays Pulse cannot determine session boundaries and omits the session fields.

**The Pulse-Data playlist is cluttering my library**
This is expected — Pulse stores each user's data in a regular, private Navidrome playlist and it will appear alongside their other playlists. Do not delete it; Pulse will recreate it on the next scheduler run. Clients that support hidden system playlists (such as Cirque) filter it out of the normal playlist view.

**I uploaded the plugin as a different filename and now I have two plugins**
Navidrome uses the filename as the plugin ID. If you uploaded `pulse-v2.ndp` it created a separate plugin with its own empty KV store. Delete the old one, upload as `pulse.ndp`, and reconfigure. The new plugin's KV store will be empty but plays will start accumulating immediately.

**I upgraded but the version didn't change**
Restart Navidrome after replacing the file; it can keep showing the old version until restarted.

---

## Permissions Used

| Permission | Why |
|---|---|
| `kvstore` | Store play logs, genre cache, artwork cache, and generated snapshots persistently between scheduler runs |
| `users` | Identify the admin user and the users with listening history |
| `subsonicapi` | Fetch track genres, artist artwork, mood playlists and AI/My tags; create and update each allowed user's Pulse-Data playlist (acting as that user) |
| `scheduler` | Run every 5 minutes to generate updated snapshots |
| `config` | Read the configured username, time zone / UTC offset, and period toggle settings |

---

## Building from Source

Requires [TinyGo](https://tinygo.org) 0.34 or later (built and tested with 0.41). The IANA time zone database is embedded into the plugin (`time/tzdata`), which adds roughly half a megabyte but means time zones work inside the sandbox.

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

## Release History

| Version | Highlights |
|---|---|
| **1.5.0** | **Source By Content** — a new `source_by_content_type` field that splits sources by music and podcasts. Recognises the `library`, `folder` and `downloads` playback origins that Cirque Desktop now reports |
| **1.4.0** | **Per-user Pulse** — every user with listening history gets their own snapshot in their own private `Pulse-Data` playlist |
| **1.3.0** | `unknown` device/origin/mode values always rank last and never headline the `top_*` fields |
| **1.2.2** | Recognises the `artist` and `radio` playback origins |
| **1.2.1** | Fixes runs timing out on large libraries: AI tags fetched per played track, cached for 24 hours and time-budgeted. Fixes AI Tag and My Tag lookups, which previously never returned any data |
| **1.2.0** | **Time zone support** — IANA zones with daylight saving, plus periods that start at local midnight |
| **1.1.4** | Individual podcast episodes (`podcast_episode_details`), distinct-episode counting and local-time podcast dayparts |
| **1.1.3** | Real **listening persona** (`persona`) in every snapshot |
| **1.1.2** | Self-healing `Pulse-Data` playlist: a stale playlist id is detected and the playlist recreated |
| **1.1.1** | Batched storage reads so large play histories no longer hit host size limits |

---

## Roadmap

- **Per-user time zones** — today one time zone applies to every user
- Hiding the Pulse-Data playlist from standard library views at the plugin level
- Richer, user-facing explanations of each score inside the clients

---

## License

MIT
