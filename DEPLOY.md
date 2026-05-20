# Navidrome Pulse Plugin - Deployment Guide

This guide explains how to deploy the Pulse plugin to your Navidrome instance.

## Prerequisites
1.  **Navidrome v0.60.0+**: Plugins are supported in newer versions.
2.  **Plugin Support Enabled**: Ensure your Navidrome configuration includes `Plugins.Enabled = true`.

## Installation Steps (Docker)

1.  **Locate your Plugins folder**: 
    In your `docker-compose.yml`, identify the volume mapping for `/data`.
    Example: `./navidrome_data:/data`
    The plugins folder will be at `./navidrome_data/plugins`.

2.  **Upload the Plugin**:
    Copy the `pulse.ndp` file into the `plugins` folder identified above.

3.  **Restart Navidrome**:
    Restart your container to let Navidrome detect the new plugin.
    ```bash
    docker-compose restart navidrome
    ```

4.  **Verify Activation**:
    - Open Navidrome Web UI.
    - Go to **Settings > Plugins**.
    - You should see **Pulse** listed and enabled.

## Verifying Data Flow
1.  Play a few tracks on any client (Android, Windows, or Web).
2.  The plugin will automatically log these to its internal KVStore.
3.  On the 1st of the month, the Snapshot Engine will generate the JSON rollup.
4.  Your apps can then query the data via the Subsonic API using the `PULSE:` ID pattern.
