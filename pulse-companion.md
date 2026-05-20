# Pulse Companion - Client Integration Guide

This document provides the technical specifications required to integrate "Pulse" stats into your existing Android and Windows applications.

## 1. Data Retrieval Strategy (The Metadata Agent)

Pulse uses the `MetadataAgent` capability to serve its data. To retrieve Pulse reports, your apps should perform a standard Artist metadata lookup using a "Magic ID".

### Request URL Template
`GET <navidrome_url>/rest/getArtist.view?id=<PULSE_ID>&u=<user>&p=<pass>&v=1.16.1&c=PulseCompanion&f=json`

### Supported Pulse IDs
| Feature | ID Pattern | Example |
| :--- | :--- | :--- |
| **Weekly** | `PULSE:WEEKLY:YYYY-Www` | `PULSE:WEEKLY:2026-W21` |
| **Monthly** | `PULSE:MONTHLY:YYYY-MM` | `PULSE:MONTHLY:2026-05` |
| **Yearly** | `PULSE:YEARLY:YYYY` | `PULSE:YEARLY:2026` |
| **Debug** | `GENERATE_MOCK_DATA` | (Any ID containing this string) |

---

## 2. Response Parsing

The Navidrome server will return a standard Subsonic response. The Pulse data is located in the `biography` field of the `artist` object.

### Implementation Step:
1.  Fetch the JSON response.
2.  Navigate to `subsonic-response.artist.biography`.
3.  **Parse the content of the `biography` string as a separate JSON object.**

---

## 3. Pulse JSON Schema (The Snapshot)

Refer to the previous documentation for the full JSON schema of the snapshot object.

---

## 4. Development Workflow for App Testing

1.  Deploy the latest `pulse.ndp` plugin from GitHub.
2.  Enable the plugin in Settings.
3.  **Trigger Mock Data:** Call a URL containing `GENERATE_MOCK_DATA`:
    `GET .../rest/getArtist.view?id=GENERATE_MOCK_DATA&...`
4.  **Wait for Snapshot:** Restart Navidrome to force the scheduler to generate the snapshot from the mock data.
5.  **Fetch Data:** In your app or browser, request:
    `GET .../rest/getArtist.view?id=PULSE:MONTHLY:2026-05&...`
6.  Look for the `biography` field in the response.
