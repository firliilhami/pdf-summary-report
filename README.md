# PDF Money Report

Send a transaction-statement PDF to a Telegram bot; an LLM extracts the line
items and appends them to a monthly tab in a Google Sheet. The bot replies with
a summary.

```
Telegram (you send PDF)
   │  polling (bot pulls) OR webhook (Telegram pushes)
   ▼
Service (Go)
   1. filter: allowed chat ID + is a PDF
   2. download the PDF from Telegram
   3. Extractor.Extract(pdf) -> []Transaction   (Gemini by default)
   4. append rows to the YYYY-MM tab (created on demand)
   5. reply with a summary
```

Design goals: **provider-agnostic AI** (Gemini today, swap in Claude/others by
adding one file) and predictable low cost.

## Transports

The same binary supports two ways of receiving messages, selected by `TRANSPORT`:

- **`polling`** (default) - the bot pulls updates from Telegram (`getUpdates`).
  Outbound-only: no public URL, no HTTPS, no inbound port, nothing to DoS. Best
  for an always-on **$5 VPS**. Flat cost.
- **`webhook`** - Telegram pushes updates to a public HTTPS endpoint. Best for
  **Cloud Run** (scales to zero, ~$0 idle). Requires `TELEGRAM_WEBHOOK_SECRET`.

## Layout

| Path | Purpose |
|------|---------|
| `cmd/server` | wiring, transport selection, graceful shutdown |
| `internal/config` | env-based configuration |
| `internal/telegram` | Bot API client, dispatcher, webhook + polling transports |
| `internal/extractor` | `Extractor` interface + Gemini implementation |
| `internal/sheets` | monthly-tab writer |
| `internal/pipeline` | orchestration + reply formatting |
| `internal/model` | shared `Transaction` type |

## Prerequisites

1. **Telegram bot** - talk to [@BotFather](https://t.me/BotFather), `/newbot`, copy the token.
2. **Your chat ID** - message the bot, then open
   `https://api.telegram.org/bot<TOKEN>/getUpdates` and read `message.chat.id`.
   (For a group, add the bot and use the group's negative chat ID.)
3. **Gemini API key** - [Google AI Studio](https://aistudio.google.com/apikey) (free tier).
4. **Google Sheet** - create one, copy the ID from its URL
   (`docs.google.com/spreadsheets/d/<ID>/edit`).
5. **Service account** for Sheets:
   - In Google Cloud console, create a service account, download its JSON key.
   - Enable the **Google Sheets API** for the project.
   - **Share the sheet** with the service-account email (Editor).

## Test locally with Postman (no Telegram needed)

The fastest way to try extraction is the dev endpoint. It takes a PDF directly
and runs the same extract -> Sheets core the bot uses, so you don't need a bot,
a tunnel, or a captured `file_id`.

Create a `.env` (the app auto-loads it from the working directory on startup):

```bash
cp .env.example .env
```

For an extraction-only test you only need these two lines in `.env`:

```
DEV_MODE=true
GEMINI_API_KEY=...          # from AI Studio
```

Then start it and, in dev mode, `TELEGRAM_*` and `GOOGLE_SHEET_ID` are optional:

```bash
make run
```

Now in Postman:

- **Method/URL:** `POST http://localhost:8080/dev/extract`
  - add `?dry=true` to extract only and leave the sheet untouched.
- **Body:** `form-data`, key `file` (type **File**), value = your PDF.
  - Alternatively `binary` body with the raw PDF file.

Response:

```json
{
  "count": 12,
  "sheet_written": true,
  "per_month": { "2026-07": 12 },
  "transactions": [
    { "date": "2026-07-03", "category": "Food", "description": "...", "amount": -42.5 }
  ]
}
```

curl equivalent:

```bash
curl -F "file=@statement.pdf" "http://localhost:8080/dev/extract?dry=true"
```

## Run the full bot locally (polling)

Polling needs no tunnel or public URL. Fill in `.env` and run - the app loads
`.env` from the working directory automatically:

```bash
cp .env.example .env      # fill in values; TRANSPORT=polling, DEV_MODE=false
make run
```

Send a PDF to the bot in Telegram and watch the sheet fill in. (If the bot ever
had a webhook set, polling clears it automatically on startup.)

