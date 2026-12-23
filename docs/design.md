# jam

A one-screen terminal player view, like kew, for music playing in Spotify on a Mac.

- **Goal:** see the cover, song and a live visualizer, and control playback, without leaving the terminal. No Premium or API key.
- **Not included:** search, playlists, lyrics, themes, settings file.
- **Approaches:** control the Spotify app (picked: no account setup); use Spotify's Web API (adds search, needs Premium); patch discoterminal (someone else's code to maintain).

| File | Job |
|---|---|
| `spotify.go` | Current song and playback commands, through AppleScript. Another provider replaces this file's functions. |
| `cava.go` | Runs cava hidden and reads its bars. It hears all Mac sound, so it works with any provider. |
| `cover.go` | Downloads the cover, picks the colour, draws it as a sharp image (Kitty graphics) or coloured blocks. |
| `main.go` | Terminal setup, keys, layout. |
