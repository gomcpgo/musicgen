# musicgen

An MCP server for AI music generation. It turns a text description, plus optional lyrics and reference images, into a saved audio file, and it returns the lyrics as they were sung.

`musicgen` is built to put several music services behind one `generate_music` tool, the way the image generation servers do. Each service is a provider package that lists its own models. The tool's model list and prices are built from whichever providers have credentials configured.

| Provider | Models | Credential |
|---|---|---|
| Google Lyria (Gemini API) | `lyria-3.5` (default), `lyria-3-clip-preview` | `GEMINI_API_KEY` |

More providers, such as ElevenLabs Music, are planned.

## Models

| Model | Output | Price |
|---|---|---|
| `lyria-3.5` | Full songs, typically 1.5 to 3 minutes. Verse and chorus structure, with vocals or instrumental. 44.1 kHz stereo MP3, about 192 kbps | $0.08 per song |
| `lyria-3-clip-preview` | Fixed 30-second clips for jingles, loops and intros | $0.04 per song |

Lyria has no free tier, so the API key's project needs billing enabled. Generation takes 15 to 40 seconds. Google adds a SynthID watermark to all output. Prompts that ask for a named artist's voice or for copyrighted lyrics are refused.

## Setup

1. Get a Gemini API key at https://aistudio.google.com/apikey, and enable billing on its Google Cloud project.
2. Copy `.env.example` to `.env` and set `GEMINI_API_KEY`.
3. Build:

```bash
./run.sh build        # builds bin/musicgen
./run.sh test         # unit tests
./run.sh models       # list configured models and prices
```

This module uses `replace github.com/gomcpgo/mcp => ../mcp`, so clone [gomcpgo/mcp](https://github.com/gomcpgo/mcp) next to it.

### MCP client configuration

```json
{
  "mcpServers": {
    "musicgen": {
      "command": "/path/to/musicgen/bin/musicgen",
      "env": { "GEMINI_API_KEY": "your_key" }
    }
  }
}
```

## Tool: `generate_music`

| Parameter | Required | Description |
|---|---|---|
| `prompt` | yes | Genre, mood, tempo, instruments, vocal style, structure. Timestamps like `[0:00-0:15] piano intro` steer structure. |
| `output_folder` | yes | Where the audio is saved. The folder is created if it is missing. |
| `lyrics` | no | Lyrics to sing, with `[Verse]`, `[Chorus]`, `[Bridge]` and similar tags. If omitted, the model writes its own. |
| `instrumental` | no | Set to `true` for music with no vocals. |
| `duration_seconds` | no | Target length for full-song models. This is approximate: a request for 60 seconds produced 99 seconds in testing. |
| `image_paths` | no | Reference images (PNG, JPEG or WebP) for the music to match. Up to 10. |
| `model` | no | One of the configured models. |
| `filename` | no | Base file name. The extension follows the audio format, and existing files are never overwritten. |

The tool saves `<name>.mp3`. For songs with vocals it also saves `<name>.lyrics.txt`, with the sung lyrics as plain stanzas.

### Terminal mode

```bash
./run.sh generate "Calm lo-fi hip hop, vinyl crackle, soft Rhodes" ./out -instrumental
./run.sh generate "Upbeat jingle for a coffee shop" ./out lyria-3-clip-preview
./run.sh generate "Warm indie pop, female vocals" ./out -duration 90 -lyrics "[Verse]
Steam curls up by the window light
[Chorus]
One more cup and the day feels right" -name coffee-song
```

## Lyria API notes

- Requests go to `POST https://generativelanguage.googleapis.com/v1beta/interactions` with the header `Api-Revision: 2026-05-20`. The call is synchronous: there is no operation to poll.
- Lyria has no request fields for length, vocals or lyrics. The provider writes them into the prompt text.
- The response has a text step and an audio step (base64 `audio/mpeg`). The text marks sections with `[[A0]]`-style lines, where a repeated letter means a repeated section, and starts each sung line with `[:]`. Instrumentals return `<instrumental>`. The provider converts this text into plain lyrics.
- `lyria-realtime-exp` (live WebSocket streaming) and `lyria-3-pro-preview` (replaced by 3.5 at the same price) are not offered.

## License

MIT
