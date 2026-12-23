# jam

See and control the music playing in Spotify, from your Mac terminal: cover, song, progress and a live visualizer, in colors taken from the cover.

![jam in the Compact view](docs/compact.png)

![jam in the Wings view](docs/wings.png)

It controls the Spotify app you already have, so you need no Premium account and no API key.

## Install

```sh
brew install ihorvoznyi/tap/jam
```

You need macOS 14.2 or later and the [Spotify app](https://www.spotify.com/download/mac/). Homebrew also installs [cava](https://github.com/karlstav/cava), which turns the sound into bars.

Start a song in Spotify, then run `jam`.

## Permissions

- **Control Spotify:** macOS asks the first time. Click Allow.
- **Hear the sound**, for the visualizer: some terminals show a question, click Allow. Others, such as Ghostty and Terminal, cannot ask. For those, open System Settings > Privacy & Security > Screen & System Audio Recording, add your terminal under **System Audio Recording Only**, and restart jam.

The visualizer reacts to all sound on your Mac, not only Spotify. jam does not record or send any sound.

## Keys

| Key | Action |
|---|---|
| `space` | Pause or play |
| `←` / `→` | Previous or next song |
| `a` / `d` | Back or forward 5 seconds |
| `+` / `-` | Volume |
| `v` | Compact or Wings view |
| `s` | Dots or bars |
| `c` | Hide or show the controls |
| `?` | All keys |
| `q` | Quit |

jam remembers the view, the style and the hidden controls.

## Terminals

Covers are sharp in terminals with the Kitty graphics protocol, such as Ghostty and Kitty, and are drawn with colored blocks in others. The full Compact view needs 88 × 24 characters. Smaller windows get smaller layouts.

## Build

```sh
brew install go cava
go build
```

[docs/design.md](docs/design.md) explains the code.

jam is not affiliated with Spotify. [MIT license](LICENSE).
