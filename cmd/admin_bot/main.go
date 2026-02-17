package main

import (
	"fmt"
	"log"
	"sno-webapp/internal/config"
	"strconv"
	"strings"
	"time"

	tg "gopkg.in/telebot.v4"
)

var admins []int64 = []int64{1403958448}

func main() {

	cfg, err := config.MustLoad()
	if err != nil {
		log.Fatalf("Ошибка при загрузке конфигурации: %v", err)
	}

	bot, err := tg.NewBot(tg.Settings{
		Token:  cfg.GetAdminBotToken(),
		Poller: &tg.LongPoller{Timeout: 10 * time.Second},
	})

	if err != nil {
		panic(err)
	}

	bot.Handle("/start", func(c tg.Context) error {
		id := c.Sender().ID
		if c.Sender().LanguageCode == "ru" {
			if id != 970658403 && id != 1403958448 {
				return c.Send("Это бот для для связи с админами. Напишите своё сообщение...")
			} else {
				return nil
			}
		} else {
			if id != 970658403 && id != 1403958448 {
				return c.Send("This is a bot for communicating with admins. Write your message...")
			} else {
				return nil
			}
		}
	})

	bot.Handle(tg.OnText, func(c tg.Context) error {
		// All the text messages that weren't
		// captured by existing handlers.

		var (
			user     = c.Sender()
			userID   = user.ID
			username = user.Username // Get username of sender

			text    = c.Text()
			message = c.Message()
			err     error
		)

		if isAdmin(userID) {
			if message.IsReply() { // типа админчек отвечает на сообщение
				rm := message.ReplyTo
				tags := strings.Split(rm.Text, "\n")

				if c.Sender().LanguageCode == "ru" {
					if len(tags) < 3 {
						return c.Send("Некорректный вопрос")
					}
				} else {
					if len(tags) < 3 {
						return c.Send("Incorrect question")
					}
				}

				stringId := tags[1]
				id, err := strconv.ParseInt(stringId, 10, 64)
				fmt.Println(stringId)

				if c.Sender().LanguageCode == "ru" {
					if err != nil {
						return c.Send("Некорректный ID")
					}
				} else {
					if err != nil {
						return c.Send("Incorrect ID")
					}
				}

				for _, admin := range admins {
					if admin != userID {
						_, err = bot.Send(&tg.Chat{ID: admin}, "Admin @"+username+"\nTo: "+tags[0]+"\n"+text)

						if err != nil {
							return err
						}
					}
				}

				_, err = bot.Send(&tg.Chat{ID: id}, text)
				return err
			} else {
				return c.Send("Админы не могут задавать вопросы сами себе")
			}
		} else {
			for _, v := range admins {
				_, err = bot.Send(&tg.Chat{ID: v}, "@"+username+"\n"+fmt.Sprint(userID)+"\n"+text)

				if err != nil {
					return err
				}
			}

			if c.Sender().LanguageCode == "ru" {
				return c.Send("Ваше сообщение отправлено")

			} else {
				return c.Send("Your message has been sent")
			}

		}
	})

	bot.Start()
}

func isAdmin(id int64) bool {
	for _, v := range admins {
		if v == id {
			return true
		}
	}
	return false
}
