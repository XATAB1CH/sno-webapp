package main

import (
	"database/sql"
	"fmt"
	"log"
	"sno-webapp/internal/config"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"gopkg.in/telebot.v4"
)

type News struct {
	NewsID   int
	Title    string
	Link     string
	ImageURL string
}

// Подключение к базе данных
func connectToDB(cfg *config.Config) (*sql.DB, error) {
	connStr := cfg.GetDbURL()
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	return db, nil
}

// Функция для создания записи
func createNews(db *sql.DB, title, link, imageURL string) (int, error) {
	var newsID int
	err := db.QueryRow("INSERT INTO news(title, link, image_url) VALUES($1, $2, $3) RETURNING news_id", title, link, imageURL).Scan(&newsID)
	if err != nil {
		return 0, err
	}
	return newsID, nil
}

// Функция для получения всех записей
func getAllNews(db *sql.DB) ([]News, error) {
	rows, err := db.Query("SELECT news_id, title, link, image_url FROM news")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var newsList []News
	for rows.Next() {
		var news News
		if err := rows.Scan(&news.NewsID, &news.Title, &news.Link, &news.ImageURL); err != nil {
			return nil, err
		}
		// Добавляем в список
		newsList = append(newsList, news)
	}
	return newsList, nil
}

// Функция для обновления записи
func updateNews(db *sql.DB, newsID int, title, link, imageURL string) error {
	_, err := db.Exec("UPDATE news SET title = $1, link = $2, image_url = $3 WHERE news_id = $4", title, link, imageURL, newsID)
	return err
}

// Функция для удаления записи
func deleteNews(db *sql.DB, newsID int) error {
	_, err := db.Exec("DELETE FROM news WHERE news_id = $1", newsID)
	return err
}

func main() {
	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatal(err)
	}

	// Инициализация бота
	bot, err := telebot.NewBot(telebot.Settings{
		Token:  cfg.GetNewsBotToken(), // Ваш токен от BotFather
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Подключение к базе данных
	db, err := connectToDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Хендлер для команды /start
	bot.Handle("/start", func(c telebot.Context) error {
		// Простой гайд с эмодзи
		guide := `Привет! 👋 Я бот для новостей 📰

Вот команды, которые ты можешь использовать:

/add <название>, <ссылка>, <изображение_URL> - Добавить новость 📄

/list - Получить список новостей 📝

/edit <ID>, <новое название>, <новая ссылка>, <новое изображение_URL> - Редактировать новость ✏️

/delete <ID> - Удалить новость 🗑️

Просто напиши команду, и я помогу! 😊`

		bot.Send(c.Message().Chat, guide)
		return nil
	})

	// Команда для добавления записи
	bot.Handle("/add", func(c telebot.Context) error {
		text := strings.TrimSpace(c.Message().Text)
		if len(text) <= 5 { // Проверка на длину текста команды
			bot.Send(c.Message().Chat, "Неверный формат команды. Используйте: /add <название>, <ссылка>, <изображение_URL>")
			return nil
		}

		// Получаем текст без "/add "
		text = text[5:]
		parts := strings.SplitN(text, ",", 3)
		if len(parts) < 3 {
			bot.Send(c.Message().Chat, "Используйте формат: /add <название>, <ссылка>, <изображение_URL>")
			return nil
		}

		title := strings.TrimSpace(parts[0])
		link := strings.TrimSpace(parts[1])
		imageURL := strings.TrimSpace(parts[2])

		newsID, err := createNews(db, title, link, imageURL)
		if err != nil {
			bot.Send(c.Message().Chat, "Ошибка при добавлении записи.")
			return nil
		}

		bot.Send(c.Message().Chat, fmt.Sprintf("Запись добавлена с ID: %d", newsID))
		return nil
	})

	// Команда для получения всех записей
	bot.Handle("/list", func(c telebot.Context) error {
		newsList, err := getAllNews(db)
		if err != nil {
			bot.Send(c.Message().Chat, "Ошибка при получении записей.")
			return nil
		}

		if len(newsList) == 0 {
			bot.Send(c.Message().Chat, "Нет новостей в базе данных.")
			return nil
		}

		var response strings.Builder
		for _, news := range newsList {
			response.WriteString(fmt.Sprintf("ID: %d, Title: %s, Link: %s, Image URL: %s\n", news.NewsID, news.Title, news.Link, news.ImageURL))
		}

		bot.Send(c.Message().Chat, response.String())
		return nil
	})

	// Команда для редактирования записи
	bot.Handle("/edit", func(c telebot.Context) error {
		text := strings.TrimSpace(c.Message().Text)
		if len(text) <= 5 { // Проверка на длину текста команды
			bot.Send(c.Message().Chat, "Неверный формат команды. Используйте: /edit <ID>, <новое название>, <новая ссылка>, <новое изображение_URL>")
			return nil
		}

		text = strings.TrimSpace(c.Message().Text[6:]) // Получаем текст без "/edit "
		parts := strings.SplitN(text, ",", 4)
		if len(parts) < 4 {
			bot.Send(c.Message().Chat, "Используйте формат: /edit <ID>, <новое название>, <новая ссылка>, <новое изображение_URL>")
			return nil
		}
		id := strings.TrimSpace(parts[0])
		title := strings.TrimSpace(parts[1])
		link := strings.TrimSpace(parts[2])
		imageURL := strings.TrimSpace(parts[3])

		idInt, err := strconv.Atoi(id)
		if err != nil {
			bot.Send(c.Message().Chat, "Неверный ID.")
			return nil
		}

		err = updateNews(db, idInt, title, link, imageURL)
		if err != nil {
			bot.Send(c.Message().Chat, "Ошибка при редактировании записи.")
			return nil
		}

		bot.Send(c.Message().Chat, "Запись обновлена успешно!")
		return nil
	})

	// Команда для удаления записи
	bot.Handle("/delete", func(c telebot.Context) error {
		text := strings.TrimSpace(c.Message().Text)
		if len(text) <= 7 { // Проверка на длину текста команды
			bot.Send(c.Message().Chat, "Неверный формат команды. Используйте: /delete <ID>")
			return nil
		}

		text = strings.TrimSpace(c.Message().Text[8:]) // Получаем текст без "/delete "
		id := strings.TrimSpace(text)

		idInt, err := strconv.Atoi(id)
		if err != nil {
			bot.Send(c.Message().Chat, "Неверный ID.")
			return nil
		}

		err = deleteNews(db, idInt)
		if err != nil {
			bot.Send(c.Message().Chat, "Ошибка при удалении записи.")
			return nil
		}

		bot.Send(c.Message().Chat, "Запись удалена успешно!")
		return nil
	})

	// Запуск бота
	bot.Start()
}
