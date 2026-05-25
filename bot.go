//go:build !opencv

package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"

	"github.com/FuzzyLogicMgn/sudoku-solver/vision_opencv"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const MAX_FILE_SIZE = 10 * 1024 * 1024

func StartBot(addr string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{bot.WithDefaultHandler(handleTg)}
	if *debug {
		opts = append(opts, bot.WithDebug())
	}
	b, err := bot.New(*botToken, opts...)
	if err != nil {
		return err
	}

	certFile, err := os.Open(*certPath)
	if err != nil {
		return err
	}
	_, err = b.SetWebhook(ctx, &bot.SetWebhookParams{
		URL: *webhookUrl,
		Certificate: &models.InputFileUpload{
			Filename: certFile.Name(),
			Data:     certFile,
		},
	})
	if err != nil {
		return err
	}

	go func() {
		err := http.ListenAndServeTLS(addr, *certPath, *keyPath, b.WebhookHandler())
		if err != nil {
			log.Println(err)
		}
	}()

	b.StartWebhook(ctx)
	return nil
}

func reportBotError(ctx context.Context, b *bot.Bot, update *models.Update, err error, reason string) {
	log.Println("error on process tg request", reason, err, *update)
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "error on process request: " + reason,
	})
}

func handleTg(ctx context.Context, b *bot.Bot, update *models.Update) {
	defer func() {
		if err := recover(); err != nil {
			reportBotError(ctx, b, update, fmt.Errorf("%s", err), "unexpected error")
		}
	}()

	if 0 < len(update.Message.Photo) {
		photoID := update.Message.Photo[len(update.Message.Photo)-1].FileID
		if photoID != "" {
			photo, err := b.GetFile(ctx, &bot.GetFileParams{
				FileID: photoID,
			})
			if err != nil {
				reportBotError(ctx, b, update, err, "internal error")
				return
			}

			if MAX_FILE_SIZE < photo.FileSize {
				reportBotError(ctx, b, update, err, "image is too large (> 10Mb)")
				return
			}

			rs, err := http.Get(b.FileDownloadLink(photo))
			if err != nil {
				reportBotError(ctx, b, update, err, "internal error")
				return
			}
			defer rs.Body.Close()

			imageBytes, err := io.ReadAll(rs.Body)
			if err != nil {
				reportBotError(ctx, b, update, err, "internal error")
				return
			}

			res, err := vision_opencv.ParseSudokuImageBytes(imageBytes, photo.FilePath, false)
			if err != nil {
				reportBotError(ctx, b, update, err, err.Error())
				return
			}

			_, solution, err := solveSudoku(res.SudokuLine)
			if err != nil {
				reportBotError(ctx, b, update, err, err.Error())
				return
			}

			reader, err := vision_opencv.MakeSolutionImageBytes(res, solution.SudokuLine())
			if err != nil {
				reportBotError(ctx, b, update, err, err.Error())
				return
			}

			b.SendPhoto(ctx, &bot.SendPhotoParams{
				ChatID: update.Message.Chat.ID,
				Photo: &models.InputFileUpload{
					Filename: "answer.png",
					Data:     reader,
				},
			})
			return
		}
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "sudoku image file (.jpeg, .png) expected",
	})
}
