#!/bin/bash

FOLDER_ID="${1:-b1gkb8uc68g0tpe8ef20}"
GATEWAY_NAME="telegram-bot-gateway"
SPEC_FILE="yandex-api-gateway/telegram-bot-gateway.yaml"

if [ ! -f "$SPEC_FILE" ]; then
    echo "Error: $SPEC_FILE not found"
    exit 1
fi

echo "Creating API Gateway: $GATEWAY_NAME"
yc serverless api-gateway create \
    --name "$GATEWAY_NAME" \
    --description "API Gateway for Telegram bot" \
    --spec "$SPEC_FILE" \
    --folder-id "$FOLDER_ID"

echo ""
echo "Getting API Gateway info..."
yc serverless api-gateway get --name "$GATEWAY_NAME" --folder-id "$FOLDER_ID"

echo ""
echo "API Gateway created successfully!"
echo "Use the domain from the output above to set webhook:"
echo "curl -X POST \"https://api.telegram.org/bot<YOUR_BOT_TOKEN>/setWebhook?url=https://<gateway-domain>/webhook\""

