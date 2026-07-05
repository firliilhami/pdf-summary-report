.PHONY: build run test vet tidy docker deploy

# --- Cloud Run deploy config (override on the command line) ---
PROJECT ?= $(shell gcloud config get-value project 2>/dev/null)
REGION  ?= asia-southeast2
SERVICE ?= pdf-money-report
IMAGE   ?= $(REGION)-docker.pkg.dev/$(PROJECT)/$(SERVICE)/$(SERVICE):latest

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

docker:
	docker build -t $(IMAGE) .

# Build in the cloud and deploy in one step (no local Docker needed).
# --max-instances 2 caps worst-case compute cost under a traffic flood.
deploy:
	gcloud run deploy $(SERVICE) \
		--source . \
		--region $(REGION) \
		--allow-unauthenticated \
		--max-instances 2 \
		--concurrency 20 \
		--cpu 1 \
		--memory 512Mi \
		--timeout 120 \
		--set-env-vars TRANSPORT=webhook,AI_PROVIDER=gemini,GEMINI_MODEL=gemini-2.5-flash \
		--set-secrets TELEGRAM_BOT_TOKEN=TELEGRAM_BOT_TOKEN:latest,TELEGRAM_WEBHOOK_SECRET=TELEGRAM_WEBHOOK_SECRET:latest,GEMINI_API_KEY=GEMINI_API_KEY:latest,GOOGLE_SHEET_ID=GOOGLE_SHEET_ID:latest,TELEGRAM_ALLOWED_CHAT_IDS=TELEGRAM_ALLOWED_CHAT_IDS:latest
