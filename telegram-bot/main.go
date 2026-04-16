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
	backendURL       = getEnv("BACKEND_URL", "http://backend:8080")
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
		return err
	}

	resp, err := http.Post(url, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Telegram API error: %s", string(body))
	}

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
			"Рост: %.1f см\n"+
			"Вес: %.1f кг\n"+
			"Гражданство: %s\n"+
			"Роль: %s\n"+
			"ID команды: %d",
		player.Name, player.Surname,
		player.Age,
		float64(player.Height)/10,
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
				"/list - Получить список всех игроков\n"+
				"/player <id> - Получить информацию об игроке по ID\n"+
				"/help - Показать эту справку",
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

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var update Update
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if update.Message.Text != "" {
		text := update.Message.Text
		chatID := update.Message.Chat.ID

		if strings.HasPrefix(text, "/") {
			parts := strings.Fields(text)
			command := parts[0]
			args := parts[1:]
			if err := handleCommand(chatID, command, args); err != nil {
				fmt.Printf("Error handling command: %v\n", err)
			}
		} else {
			sendMessage(chatID,
				"Используйте команды для взаимодействия с ботом.\n"+
					"Введите /help для списка команд.",
			)
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func main() {
	if telegramBotToken == "" {
		fmt.Fprintf(os.Stderr, "ERROR: TELEGRAM_BOT_TOKEN environment variable is required\n")
		os.Exit(1)
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/webhook", webhookHandler)

	port := getEnv("PORT", "8080")
	fmt.Printf("Telegram bot server starting on port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
		os.Exit(1)
	}
}

