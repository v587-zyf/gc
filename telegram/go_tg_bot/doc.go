package go_tg_bot

import (
	"context"

	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/PaulSonOfLars/gotgbot/v2/ext"
)

var defTgBot *TgBot

func InitTgBot(ctx context.Context, opts ...any) (err error) {
	defTgBot = NewTgBot()
	if err = defTgBot.Init(ctx, opts...); err != nil {
		return err
	}

	return nil
}

func Get() *gotgbot.Bot {
	if defTgBot == nil {
		return nil
	}
	return defTgBot.Get()
}

func GetCtx() context.Context {
	if defTgBot == nil {
		return nil
	}
	return defTgBot.GetCtx()
}

func AddHandle(handler ext.Handler) {
	if defTgBot == nil {
		return
	}
	defTgBot.AddHandle(handler)
}

func Start() {
	if defTgBot == nil {
		return
	}
	defTgBot.Start()
}

func StartWebHook() {
	if defTgBot == nil {
		return
	}
	defTgBot.StartWebHook()
}

func ProcessUpdate(update *gotgbot.Update) error {
	if defTgBot == nil {
		return nil
	}
	return defTgBot.ProcessUpdate(update)
}
