# Pulse Companion - Client Integration Guide

This document provides the technical specifications required to integrate "Pulse" stats into your existing Android and Windows applications.

## 1. Data Retrieval Strategy (The Lyrics Hack)

Since Navidrome validates Artist IDs before calling plugins, we use the `LyricsProvider` capability for data retrieval. This allows us to use arbitrary strings that bypass the database check.

### Request URL Template
`GET <navidrome_url>/rest/getLyrics.view?artist=PULSE&title=<PULSE_PERIOD>&u=<user>&p=<pass>&v=1.16.1&c=PulseCompanion&f=json`

### Supported Pulse Titles
| Feature | Title Pattern | Example |
| :--- | :--- | :--- |
| **Weekly** | `WEEKLY:YYYY-Www` | `WEEKLY:2026-W21` |
| **Monthly** | `MONTHLY:YYYY-MM` | `MONTHLY:2026-05` |
| **Yearly** | `YEARLY:YYYY` | `YEARLY:2026` |
| **Debug** | `DEBUG:GENERATE_MOCK_DATA` | (Triggers data generation) |

---

## 2. Response Parsing

The Navidrome server will return a standard Subsonic response. The Pulse data is located in the `lyrics` field.

### Implementation Step:
1.  Fetch the JSON response.
2.  Navigate to `subsonic-response.lyrics.lyrics`.
3.  **Parse the content of the `lyrics` string as a separate JSON object.**

---

## 3. Pulse JSON Schema (The Snapshot)

Refer to the previous documentation for the full JSON schema of the snapshot object.

---

## 4. Development Workflow for App Testing

1.  Deploy the latest `pulse.ndp` plugin (the one with the Lyrics Hack).
2.  Enable the plugin in Settings.
3.  **Trigger Mock Data:** Call the `DEBUG` trigger once:
    `GET .../rest/getLyrics.view?artist=PULSE&title=DEBUG:GENERATE_MOCK_DATA&...`
4.  **Wait for Snapshot:** Restart Navidrome to force the scheduler to generate the snapshot from the mock data.
5.  **Fetch Data:** In your app or browser, request:
    `GET .../rest/getLyrics.view?artist=PULSE&title=MONTHLY:2026-05&...`
6.  Look for the `lyrics` field in the response.
