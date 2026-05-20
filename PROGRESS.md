# Navidrome Pulse Plugin - Roadmap & Progress

## 🟢 Phase 1: Architecture & Foundation
- [x] **Tech Stack Selection:** Wasm (Extism) + Go (TinyGo).
- [x] **Permission Manifest:** Defined `kvstore` and `users` permissions in `manifest.json`.
- [x] **Data Persistence Strategy:** Utilized Navidrome's `KVStore` for logs and snapshots.
- [x] **API Workaround (The "Metadata Hack"):** Implemented `nd_metadata_get_artist_info` to serve JSON via Subsonic metadata fields.

## 🟡 Phase 2: Core Plugin Implementation
- [x] **Scrobble Capture:** Implemented `nd_scrobbler_scrobble` to log plays with metadata (Artist, Duration, Genre, Source).
- [x] **Log Serialization:** Implemented KVStore key-spacing (`logs:<user>:<ts>`).
- [x] **API Router Logic:** Implemented detection for `PULSE:` IDs in the metadata agent.
- [x] **Snapshot Engine (Aggregation):**
    - [x] Implement logic to iterate through KVStore logs.
    - [x] Implement sorting/ranking for Top Artists/Genres.
    - [x] Implement time calculation (minutes listened).
- [x] **Snapshot Scheduler:** Integrate with Navidrome's scheduler to trigger monthly/yearly rollups.

## 🔴 Phase 3: Build & Deployment
- [x] **Build Script:** Created `Makefile` for TinyGo compilation.
- [x] **Packaging Tooling:** Implemented automated `.ndp` bundling.
- [x] **Deployment Guide:** Created `DEPLOY.md` for Docker-based installs.

## 🔵 Phase 4: App Integration & Testing
- [x] **Mock Data Generation:** Created `PULSE:DEBUG:GENERATE_MOCK_DATA` trigger to populate history.
- [x] **API Validation:** Verified Subsonic JSON response format with `biography` payload.
- [ ] **Android/Windows Implementation:** (External to plugin) Update apps to call the new "Pulse" IDs.

## 🟣 Phase 5: Advanced Features & Optimization
- [x] **The "Obsession" Stat:** Identify and rank tracks played repetitively in short windows.
- [x] **Rich Metadata:** Include direct URLs for high-res artist imagery using Navidrome host services.
- [x] **Listener Persona:** Implement "Discovery vs. Comfort" scores to track musical exploration.
- [x] **Data Retention & Pruning:** Add settings to automatically delete raw logs after snapshots are generated to save space.
- [x] **Human-Readable Summaries:** Generate a text-based "Pulse Story" alongside the raw JSON for easy sharing.

---
*Last Updated: 2026-05-20*
