# Pulse Companion - Client Integration Guide

This document provides the technical specifications required to integrate "Pulse" stats into your existing Android and Windows applications.

## 1. Data Retrieval Strategy (The Metadata Hack)

Since the plugin uses a `MetadataAgent` to bypass Navidrome's routing restrictions, your apps should treat Pulse requests as standard Artist metadata lookups.

### Request URL Template
`GET <navidrome_url>/rest/getArtist.view?id=<PULSE_ID>&u=<user>&p=<pass>&v=1.16.1&c=PulseCompanion&f=json`

### Supported Pulse IDs
| Feature | ID Pattern | Example |
| :--- | :--- | :--- |
| **Weekly** | `PULSE:WEEKLY:YYYY-Www` | `PULSE:WEEKLY:2026-W21` |
| **Monthly** | `PULSE:MONTHLY:YYYY-MM` | `PULSE:MONTHLY:2026-05` |
| **Yearly** | `PULSE:YEARLY:YYYY` | `PULSE:YEARLY:2026` |
| **Debug** | `PULSE:DEBUG:GENERATE_MOCK_DATA` | (Triggers data generation) |

---

## 2. Response Parsing

The Navidrome server will return a standard Subsonic response. The Pulse data is located in the `biography` field of the `artist` object.

### Implementation Step:
1.  Fetch the JSON response.
2.  Navigate to `subsonic-response.artist.biography`.
3.  **Parse the content of the `biography` string as a separate JSON object.**

---

## 3. Pulse JSON Schema (The Snapshot)

This is the object you will find inside the `biography` string:

```json
{
  "period": "2026-05",
  "total_minutes": 1240,
  "summary": "In 2026-05, you listened to 1240 minutes...",
  "top_artists": [
    {
      "name": "The Midnight",
      "count": 42,
      "image_url": "/rest/getCoverArt.view?id=a123&size=300"
    }
  ],
  "top_genres": [
    { "name": "Synthwave", "count": 120 }
  ],
  "sources": {
    "Android": 800,
    "Windows": 440
  },
  "persona": {
    "discovery_score": 65,
    "style": "Explorer",
    "new_artists": ["Gunship", "Carpenter Brut"]
  },
  "obsession": {
    "track_name": "Shadows",
    "artist": "The Midnight",
    "play_count": 12,
    "date": "2026-05-12"
  }
}
```

---

## 4. UI/UX Implementation Recommendations

### A. The "Wrapped" Story (Vertical Slides)
- **Slide 1: The Summary.** Display the `summary` text over a dynamic gradient background.
- **Slide 2: The Minutes.** Large typography for `total_minutes`.
- **Slide 3: Top Artists.** Use the `image_url` to show a 3x3 or 2x2 grid of your top artists.
- **Slide 4: The Persona.** Display the `style` (e.g., "Explorer") with an icon and the `discovery_score`.
- **Slide 5: The Obsession.** Highlight the one track you couldn't stop playing on that specific `date`.

### B. Platform Breakdown
Use the `sources` map to show a small chart or text footer:
*"You spent 65% of your time on Android this month."*

### C. Error Handling
If the `biography` contains `{"error": "..."}`, show a "Still collecting data" screen with an explanation that the month isn't over or the scheduler hasn't run yet.

---

## 5. Development Workflow for App Testing

1.  Deploy the `pulse.ndp` plugin to Navidrome.
2.  Enable the plugin in Settings.
3.  **Trigger Mock Data:** Call the `GENERATE_MOCK_DATA` ID once via your app or browser.
4.  **Wait for Snapshot:** In your app, request `PULSE:MONTHLY:2026-05`.
5.  If it returns an error, the scheduler hasn't run. You can manually trigger a snapshot by waiting for the next minute or restarting Navidrome.
