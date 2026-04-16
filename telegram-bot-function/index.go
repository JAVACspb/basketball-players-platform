package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var (
	backendURL       = getEnv("BACKEND_URL", "")
	telegramBotToken = getEnv("TELEGRAM_BOT_TOKEN", "")
)

type Update struct {
	UpdateID int     `json:"update_id"`
	Message  Message `json:"message"`
}

type Message struct {
	MessageID int    `json:"message_id"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type SendMessageRequest struct {
	ChatID    int64  `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode,omitempty"`
}

type Player struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	Age         int    `json:"age"`
	Height      int    `json:"height"`
	Weight      int    `json:"weight"`
	Citizenship string `json:"citizenship"`
	Role        string `json:"role"`
	TeamID      int64  `json:"teamId"`
}

type HTTPResponse struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func callBackendAPI(path, method string, body io.Reader) ([]byte, error) {
	url := backendURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func sendMessage(chatID int64, text string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", telegramBotToken)

	reqBody := SendMessageRequest{
		ChatID:    chatID,
		Text:      text,
		ParseMode: "HTML",
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Printf("ERROR: Failed to marshal request: %v\n", err)
		return err
	}

	resp, err := http.Post(url, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		fmt.Printf("ERROR: Failed to send HTTP request: %v\n", err)
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		fmt.Printf("ERROR: Telegram API returned status %d: %s\n", resp.StatusCode, string(body))
		return fmt.Errorf("Telegram API error: %s", string(body))
	}

	fmt.Printf("INFO: Message sent successfully to chat %d\n", chatID)
	return nil
}

func formatPlayersList(players []Player) string {
	if len(players) == 0 {
		return "Игроки не найдены."
	}

	var sb strings.Builder
	sb.WriteString("<b>Список игроков:</b>\n\n")
	for i, player := range players {
		sb.WriteString(fmt.Sprintf("%d. <b>%s %s</b>\n", i+1, player.Name, player.Surname))
		sb.WriteString(fmt.Sprintf("   Возраст: %d, Роль: %s\n", player.Age, player.Role))
		sb.WriteString(fmt.Sprintf("   ID: %d\n\n", player.ID))
	}
	return sb.String()
}

func formatPlayerInfo(player Player) string {
	return fmt.Sprintf(
		"<b>%s %s</b>\n"+
			"Возраст: %d\n"+
			"Рост: %.2fм\n"+
			"Вес: %.2fкг\n"+
			"Гражданство: %s\n"+
			"Роль: %s\n"+
			"ID команды: %d",
		player.Name, player.Surname,
		player.Age,
		float64(player.Height)/100,
		float64(player.Weight)/1000,
		player.Citizenship,
		player.Role,
		player.TeamID,
	)
}

func handleCommand(chatID int64, command string, args []string) error {
	switch command {
	case "/start":
		return sendMessage(chatID,
			"🏀 <b>Basketball Players Bot</b>\n\n"+
				"Доступные команды:\n"+
				"/list - Список игроков\n"+
				"/player <id> - Информация об игроке\n"+
				"/help - Помощь",
		)

	case "/help":
		return sendMessage(chatID,
			"📋 <b>Доступные команды:</b>\n\n"+
				"/start - Начать работу с ботом\n"+
				"/list - Получить список всех игроков\n"+
				"/player <id> - Получить информацию об игроке по ID\n"+
				"/help - Показать эту справку\n\n"+
				"<i>Пример: /player 1</i>",
		)

	case "/list":
		data, err := callBackendAPI("/players?page_size=20&page_number=1", "GET", nil)
		if err != nil {
			return sendMessage(chatID, fmt.Sprintf("❌ Ошибка: %v", err))
		}

		var players []Player
		if err := json.Unmarshal(data, &players); err != nil {
			return sendMessage(chatID, fmt.Sprintf("❌ Ошибка парсинга: %v", err))
		}

		return sendMessage(chatID, formatPlayersList(players))

	case "/player":
		if len(args) == 0 {
			return sendMessage(chatID, "❌ Укажите ID игрока: /player <id>")
		}

		playerID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return sendMessage(chatID, "❌ ID должен быть числом")
		}

		data, err := callBackendAPI(fmt.Sprintf("/players/%d", playerID), "GET", nil)
		if err != nil {
			return sendMessage(chatID, fmt.Sprintf("❌ Ошибка: %v", err))
		}

		var player Player
		if err := json.Unmarshal(data, &player); err != nil {
			return sendMessage(chatID, fmt.Sprintf("❌ Ошибка парсинга: %v", err))
		}

		return sendMessage(chatID, formatPlayerInfo(player))

	default:
		return sendMessage(chatID, "❌ Неизвестная команда. Используйте /help для списка команд.")
	}
}

type APIGatewayRequest struct {
	Body string `json:"body"`
}

func Handler(req []byte) (*HTTPResponse, error) {
	fmt.Printf("INFO: Handler called with request: %s\n", string(req))
	
	if telegramBotToken == "" {
		fmt.Printf("ERROR: TELEGRAM_BOT_TOKEN not set\n")
		return &HTTPResponse{
			StatusCode: 500,
			Body:       `{"error": "TELEGRAM_BOT_TOKEN not set"}`,
		}, nil
	}

	var apiReq APIGatewayRequest
	var bodyData []byte
	
	if err := json.Unmarshal(req, &apiReq); err == nil && apiReq.Body != "" {
		bodyData = []byte(apiReq.Body)
		fmt.Printf("INFO: Extracted body from API Gateway request\n")
	} else {
		bodyData = req
		fmt.Printf("INFO: Using request as body directly\n")
	}

	var update Update
	if err := json.Unmarshal(bodyData, &update); err != nil {
		fmt.Printf("ERROR: Failed to unmarshal request body: %v, body: %s\n", err, string(bodyData))
		return &HTTPResponse{
			StatusCode: 400,
			Body:       `{"error": "Invalid request body"}`,
		}, nil
	}

	fmt.Printf("INFO: Update received: update_id=%d, message_text=%s, chat_id=%d\n", 
		update.UpdateID, update.Message.Text, update.Message.Chat.ID)

	if update.Message.Text != "" {
		text := update.Message.Text
		chatID := update.Message.Chat.ID

		if strings.HasPrefix(text, "/") {
			parts := strings.Fields(text)
			command := parts[0]
			args := parts[1:]
			fmt.Printf("INFO: Handling command: %s with args: %v\n", command, args)
			if err := handleCommand(chatID, command, args); err != nil {
				fmt.Printf("ERROR: Error handling command: %v\n", err)
			}
		} else {
			fmt.Printf("INFO: Sending default message to chat %d\n", chatID)
			if err := sendMessage(chatID,
				"Используйте команды для взаимодействия с ботом.\n"+
					"Введите /help для списка команд.",
			); err != nil {
				fmt.Printf("ERROR: Failed to send default message: %v\n", err)
			}
		}
	}

	response := map[string]bool{"ok": true}
	body, _ := json.Marshal(response)

	return &HTTPResponse{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(body),
	}, nil
}

func main() {}

