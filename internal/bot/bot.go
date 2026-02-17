package bot

import (
	"fmt"
	"os"
	"sno-webapp/internal/config"
	"time"

	tg "gopkg.in/telebot.v4"
)

type Bot struct {
	telegramBot *tg.Bot
}

// Ваши тексты и данные
var aboutText = "Здесь будет ваш текст о нас. Вы можете отредактировать его."
var facultyText = `
1. Факультет ....`
var committeesText = `
1. Комитет по ....`
var websiteURL = "https://gubkin.ru/university_life/obsh_organizacii/sno/"

// Инициализация бота
func New(cfg *config.Config) (*Bot, error) {
	token := cfg.GetBotToken()

	pref := tg.Settings{
		Poller:    &tg.LongPoller{Timeout: 10 * time.Second},
		ParseMode: tg.ModeMarkdown,
		Token:     token,
	}

	// Создание бота
	bot, err := tg.NewBot(pref)
	if err != nil {
		return nil, err
	}

	// Регистрация команды /start
	bot.Handle("/start", HandleStart)

	// Регистрация обработчика кнопок
	bot.Handle("/about", HandleAbout)
	bot.Handle("/team", HandleTeam)
	bot.Handle("/faculties", HandleFaculties)
	bot.Handle("/committees", HandleCommittees)
	bot.Handle("/website", HandleWebsite)

	return &Bot{
		telegramBot: bot,
	}, nil
}

func (b *Bot) Run() {
	b.telegramBot.Start()
}

func (b *Bot) Stop() {
	b.telegramBot.Stop()
}

// Обработчик команды /start
func HandleStart(c tg.Context) error {
	// Проверка на необрабатываемые сообщения
	// Проверка на спам

	webAppUrl := os.Getenv("WEBAPP_URL")

	// Создание меню и веб-приложения
	menu := &tg.ReplyMarkup{ResizeKeyboard: true}
	webApp := &tg.WebApp{URL: webAppUrl}

	// Создание кнопок и текста
	var appButton tg.Btn
	var text string

	appButton = menu.WebApp("Запустить", webApp)
	text = "Привет! Это официальное приложение СНО"

	// Добавление кнопок в меню
	menu.Inline(
		menu.Row(appButton),
	)

	return c.Send(text, menu)
}

// Обработка кнопки "О нас"
func HandleAbout(c tg.Context) error {
	msg := fmt.Sprintf("О нас: " + aboutText)
	return c.Send(msg)
}

// Обработка кнопки "Состав"
func HandleTeam(c tg.Context) error {
	msg := fmt.Sprintf("Наш состав: " + aboutText)
	return c.Send(msg)
}

func HandleFaculties(c tg.Context) error {
	msg := fmt.Sprintf(
		"СНО на факультетах: " + facultyText,
	)
	return c.Send(msg)
}

func HandleCommittees(c tg.Context) error {
	msg := fmt.Sprintf(
		"Комитеты: " + committeesText,
	)
	return c.Send(msg)
}

func HandleWebsite(c tg.Context) error {
	msg := fmt.Sprintf(
		"Страница на сайте: " + websiteURL,
	)
	return c.Send(msg)
}
