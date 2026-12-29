# totext

Local audio/video transcription to text via [Parakeet Ultra](https://huggingface.co/handy-computer/parakeet-ultra-gguf) and [whisper.cpp](https://github.com/ggml-org/whisper.cpp) — no cloud, runs on your machine's GPU/CPU.

```
totext lecture.mp4
totext --srt talk.mp3
totext -l en interview.wav
```

The output is a `.txt` file (or `.srt` with timestamps via `--srt`) next to the source file.

## Install

### macOS / Linux (Homebrew)

```bash
brew install yakovlef/totext/totext
```

Homebrew installs `ffmpeg` and `transcribe-cpp` for you. totext downloads the model (~740MB) itself on first run.

### Other ways

Download the binary for your OS from the [releases page](https://github.com/yakovlef/totext/releases) and put it on your `PATH`. On first run, `totext` checks dependencies and offers to install anything missing:

- macOS/Linux — via Homebrew, if available
- Linux without Homebrew — `ffmpeg` via apt/dnf/pacman; `transcribe-cli` needs to be built manually ([instructions](https://github.com/handy-computer/transcribe.cpp#build)) or installed via Homebrew
- Windows — `ffmpeg` via `winget`; `transcribe-cli` needs to be built manually or run via WSL2 + Homebrew

Check dependency status any time:

```bash
totext doctor
```

## Flags

| Flag | Default | Description |
|---|---|---|
| `-l, --lang` | `ru` | transcription language |
| `--srt` | off | timestamped subtitles (`.srt`) instead of `.txt` |
| `--keep-audio` | off | keep the intermediate `.wav` file |
| `--model` | by language | `parakeet`, `whisper`, or a path to your own model |

## Models

| Model | Used for | Engine |
|---|---|---|
| Parakeet Ultra | 25 European languages, including Russian and English, and `-l auto` | [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) |
| Whisper large-v3-turbo | all other languages, or `--model whisper` | [whisper.cpp](https://github.com/ggml-org/whisper.cpp) |

Custom `.gguf` models run through transcribe.cpp, anything else through whisper.cpp. The path can also be set via `$TOTEXT_MODEL`; `$WHISPER_MODEL` only replaces the Whisper model.

## Build from source

```bash
git clone https://github.com/yakovlef/totext
cd totext
go build -o totext .
```

## License

MIT
