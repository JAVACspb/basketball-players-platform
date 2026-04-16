#!/bin/bash

FOLDER_ID="${1:-b1gkb8uc68g0tpe8ef20}"
FUNCTION_NAME="telegram-bot"
RUNTIME="golang121"
ENTRYPOINT="main.Handler"
MEMORY="128m"
TIMEOUT="10s"

if [ -z "$TELEGRAM_BOT_TOKEN" ]; then
    echo "Error: TELEGRAM_BOT_TOKEN environment variable is required"
    exit 1
fi

if [ -z "$BACKEND_URL" ]; then
    echo "Error: BACKEND_URL environment variable is required"
    echo "Example: BACKEND_URL=http://<INGRESS_IP>/api"
    exit 1
fi

echo "Building function..."
cd telegram-bot-function
go mod tidy
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bootstrap index.go

echo "Creating function archive..."
zip -r function.zip bootstrap go.mod

echo "Creating or updating function..."
yc serverless function create \
    --name "$FUNCTION_NAME" \
    --folder-id "$FOLDER_ID" \
    2>/dev/null || echo "Function already exists, updating..."

yc serverless function version create \
    --function-name "$FUNCTION_NAME" \
    --runtime "$RUNTIME" \
    --entrypoint "$ENTRYPOINT" \
    --memory "$MEMORY" \
    --execution-timeout "$TIMEOUT" \
    --source-path function.zip \
    --environment "TELEGRAM_BOT_TOKEN=$TELEGRAM_BOT_TOKEN,BACKEND_URL=$BACKEND_URL" \
    --folder-id "$FOLDER_ID"

echo "Creating HTTP trigger..."
yc serverless trigger create http \
    --name "${FUNCTION_NAME}-http" \
    --function-name "$FUNCTION_NAME" \
    --folder-id "$FOLDER_ID" \
    --path /webhook \
    2>/dev/null || echo "Trigger already exists, skipping..."

echo "Getting function URL..."
sleep 2
FUNCTION_URL=$(yc serverless trigger get --name "${FUNCTION_NAME}-http" --folder-id "$FOLDER_ID" --format json 2>/dev/null | jq -r '.http_invoke_url // empty')

if [ -z "$FUNCTION_URL" ]; then
    echo "Warning: Could not get function URL automatically"
    echo "Get it manually: yc serverless trigger get --name ${FUNCTION_NAME}-http --folder-id $FOLDER_ID"
else
    echo ""
    echo "Function deployed successfully!"
    echo "Function URL: $FUNCTION_URL"
    echo ""
    echo "Set webhook:"
    echo "curl -X POST \"https://api.telegram.org/bot$TELEGRAM_BOT_TOKEN/setWebhook?url=$FUNCTION_URL\""
fi

cd ..
