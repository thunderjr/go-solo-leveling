package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/joho/godotenv/autoload"
)

func bot() {
	bot, err := tgbotapi.NewBotAPI(os.Getenv("BOT_TOKEN"))
	if err != nil {
		log.Panic(err)
	}

	for update := range bot.GetUpdatesChan(tgbotapi.NewUpdate(0)) {
		if update.Message != nil {
			entries, err := os.ReadDir("./output-html")
			if err != nil {
				panic(err)
			}

			var chapters []string
			for _, e := range entries {
				chapters = append(chapters, fmt.Sprintf("./output-html/%s", e.Name()))
			}

			sort.Slice(chapters, func(i, j int) bool {
				a := chapters[i]
				b := chapters[j]

				partsA := strings.Split(a, "/")
				partsB := strings.Split(b, "/")

				namePartsA := strings.Split(partsA[len(partsA)-1], ".")
				namePartsB := strings.Split(partsB[len(partsB)-1], ".")

				nameA, err := strconv.Atoi(namePartsA[0])
				if err != nil {
					return false
				}

				nameB, err := strconv.Atoi(namePartsB[0])
				if err != nil {
					return false
				}

				return nameA < nameB
			})

			for _, f := range chapters {
				go func(f string, chatID int64) {
					file, err := os.ReadFile(f)
					if err != nil {
						panic(err)
					}

					telegramFile := tgbotapi.FileBytes{
						Name:  strings.ReplaceAll(f, "./output-html/", "Chapter "),
						Bytes: file,
					}

					msg := tgbotapi.NewDocument(chatID, telegramFile)
					if _, err := bot.Send(msg); err != nil {
						panic(err)
					}
				}(f, update.Message.Chat.ID)
			}
		}
	}
}
