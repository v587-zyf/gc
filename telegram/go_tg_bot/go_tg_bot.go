package go_tg_bot

import (
	"context"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
	"time"
)

type TgBot struct {
	options *TgBotOption

	ctx    context.Context
	cancel context.CancelFunc

	bot        *gotgbot.Bot
	updater    *ext.Updater
	dispatcher *ext.Dispatcher
}

func NewTgBot() *TgBot {
	t := &TgBot{
		options: NewGrpcOption(),
	}

	return t
}

func (t *TgBot) Init(ctx context.Context, option ...any) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if t.cancel != nil {
		t.cancel()
	}
	t.ctx, t.cancel = context.WithCancel(ctx)

	for _, opt := range option {
		switch o := opt.(type) {
		case Option:
			o(t.options)
		case func(*TgBotOption):
			o(t.options)
		}
	}

	t.bot, err = gotgbot.NewBot(t.options.token, nil)
	if err != nil {
		log.Error("Failed to connect to Telegram", zap.Error(err))
		return err
	}
	t.dispatcher = ext.NewDispatcher(&ext.DispatcherOpts{
		Error: func(b *gotgbot.Bot, ctx *ext.Context, err error) ext.DispatcherAction {
			log.Error("an error occurred while handling update", zap.Error(err))
			return ext.DispatcherActionNoop
		},
		MaxRoutines: ext.DefaultMaxRoutines,
	})
	t.updater = ext.NewUpdater(t.dispatcher, nil)

	return nil
}

func (t *TgBot) Get() *gotgbot.Bot {
	return t.bot
}

func (t *TgBot) GetCtx() context.Context {
	return t.ctx
}

func (t *TgBot) AddHandle(handler ext.Handler) {
	if t.dispatcher == nil {
		return
	}
	t.dispatcher.AddHandler(handler)
}

func (t *TgBot) StartWebHook() {
	if t.updater == nil || t.bot == nil {
		log.Error("tg bot not initialized")
		return
	}
	err := t.updater.StartWebhook(t.bot, t.options.webHookDir, ext.WebhookOpts{})
	if err != nil {
		panic("failed to start webhook: " + err.Error())
	}

	err = t.updater.SetAllBotWebhooks(t.options.webHookHost, &gotgbot.SetWebhookOpts{
		MaxConnections:     100,
		DropPendingUpdates: true,
	})
	if err != nil {
		panic("failed to set webhook: " + err.Error())
	}

	t.updater.Idle()
}

func (t *TgBot) Start() {
	if t.updater == nil || t.bot == nil {
		log.Error("tg bot not initialized")
		return
	}
	err := t.updater.StartPolling(t.bot, &ext.PollingOpts{
		DropPendingUpdates: true,
		GetUpdatesOpts: &gotgbot.GetUpdatesOpts{
			Timeout: 9,
			RequestOpts: &gotgbot.RequestOpts{
				Timeout: time.Second * 10,
			},
		},
	})
	if err != nil {
		panic("failed to start polling: " + err.Error())
	}

	t.updater.Idle()
}

func (t *TgBot) ProcessUpdate(update *gotgbot.Update) error {
	if t.dispatcher == nil || t.bot == nil {
		return nil
	}
	return t.dispatcher.ProcessUpdate(t.bot, update, nil)
}
