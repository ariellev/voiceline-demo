# voiceline-demo

Voice note ingestion pipeline — upload an audio recording, get back a transcript
and structured meeting notes.

```
┌──────────────┐    ┌──────────────┐    ┌─────────────┐
│  Upload      │    │  Deepgram    │    │  DeepSeek   │
│  audio file  │───▶│  transcription│───▶│  note       │
│  (multipart) │    │  (nova-3)    │    │  extraction │
└──────────────┘    └──────────────┘    └──────┬──────┘
                                               │
                                               ▼
                                      ┌──────────────────┐
                                      │  Webhook         │
                                      │  (async push to   │
                                      │  sheet/external)  │
                                      └──────────────────┘
```

## Pipeline

1. **Upload** — POST an audio file as `multipart/form-data` to `/api/v1/voice-note`.
2. **Transcribe** — Deepgram nova-3 transcribes the audio (auto-detects language).
3. **Extract** — DeepSeek extracts structured fields from the transcript: client name, deal size, summary, action items.
4. **Webhook** — (optional) extracted data is pushed asynchronously to a configured webhook URL.

## Getting started

```bash
# Copy and fill in API keys
cp .env.example .env

# Start the server with hot reload
GOROOT="" go run github.com/air-verse/air
```

Or without hot reload:

```bash
GOROOT="" go run ./cmd/voiceline-demo
```

The server starts on `http://localhost:9090`.

### Environment variables

| Variable            | Required | Default               | Description                        |
|---------------------|----------|-----------------------|------------------------------------|
| `DEEPSEEK_API_KEY`  | yes      | —                     | DeepSeek API key                   |
| `DEEPGRAM_API_KEY`  | yes      | —                     | Deepgram API key                   |
| `DEEPGRAM_LANGUAGE` | no       | `de`                  | STT language hint (e.g. `de`, `en`) |
| `WEBHOOK_URL`       | no       | —                     | Webhook URL for async note push    |
| `PORT`              | no       | `9090`                | Server port                        |

## API docs

Start the server then visit [http://localhost:9090/swagger/index.html](http://localhost:9090/swagger/index.html).

To regenerate docs after adding annotations:

```bash
swag init
```

### Manual testing with curl

```bash
# German sales update (Siemens)
curl -X POST http://localhost:9090/api/v1/voice-note \
  -F "audio=@internal/note/testdata/fox_siemens_update.mp3"

# Urgent deal escalation (VW, 2M€ at risk)
curl -X POST http://localhost:9090/api/v1/voice-note \
  -F "audio=@internal/note/testdata/toby_vw_update.mp3"
```

Example response (Siemens):

```json
{
  "status": "success",
  "raw_transcript": "Hallo Thomas, kurz als Update von unterwegs. Ich bin gerade auf dem Rückweg vom Termin bei Siemens. ...",
  "data": {
    "client_name": "Siemens",
    "deal_size": "",
    "summary": "Das Gespräch bei Siemens verlief sehr gut mit positiver Stimmung und Interesse an der Automatisierungslösung.",
    "action_items": [
      "Sicherheitsdatenblatt zur Cloud-Variante an Siemens nachreichen",
      "Am nächsten Montag beim Einkäufer von Siemens melden, um weiteres Vorgehen abzustimmen",
      "Detaillierten Bericht im CRM erstellen"
    ]
  }
}
```

Example response (VW):

```json
{
  "status": "success",
  "raw_transcript": "Thomas, wir haben ein riesiges Problem. Ich stehe gerade vor dem VW Gebäude in Wolfsburg und der 2.000.000 Deal fliegt uns um die Ohren. ...",
  "data": {
    "client_name": "Volkswagen (VW)",
    "deal_size": "2,000,000",
    "summary": "Der Deal mit VW über 2.000.000 ist aufgrund neuer EU-Regulierungen zur Datensouveränität gefährdet.",
    "action_items": [
      "Head of Compliance und Lead Architect für einen Call mit VW noch heute Nachmittag organisieren",
      "Zusage an VW vorbereiten, dass eine private Cloud Option innerhalb von 30 Tagen geliefert werden kann"
    ]
  }
}
```
```

## Docker

```bash
docker build -t voiceline-demo .
docker run -p 9090:9090 \
  -e DEEPSEEK_API_KEY=... \
  -e DEEPGRAM_API_KEY=... \
  voiceline-demo
```

## Build

```bash
go build ./cmd/voiceline-demo
```
