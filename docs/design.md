# jam

A one-screen terminal player view, like kew, for music playing in Spotify on a Mac.

- **Goal:** see the cover, song and a live visualizer, and control playback, without leaving the terminal. No Premium or API key.
- **Not included:** search, playlists, lyrics, themes.
- **Approaches:** control the Spotify app (picked: no account setup); use Spotify's Web API (adds search, needs Premium); patch discoterminal (someone else's code to maintain).

Two views, Compact and Wings, and smaller layouts for small panes. `v` changes the view and `s` changes the visualizer style in Compact. `c` hides the controls. All three are saved. Settings are in `~/Library/Application Support/jam/settings.json`: `view` is `compact` or `wings`, `visualizer` is `dots` or `bars`, `hide_keys` is `true` or `false`.

| File | Job |
|---|---|
| `main.go` | Terminal setup, keys, settings, and when to draw. |
| `layout.go` | Pane size in, element positions out. |
| `view.go` | Text, progress bar and footer. |
| `visualizer.go` | Levels, dots, bars and wings. |
| `colors.go` | Colors from the cover, in OKLCH. |
| `grid.go` | The screen as cells. Only changed cells are sent to the terminal. |
| `cover.go` | Downloads the cover and shows it as an image (Kitty graphics). |
| `spotify.go` | Current song and playback commands, through AppleScript. Another provider replaces this file's functions. |
| `sound.go` | Asks macOS for permission to hear the sound. |
| `cava.go` | Runs cava hidden and reads its bars. It hears all Mac sound, so it works with any provider. |
