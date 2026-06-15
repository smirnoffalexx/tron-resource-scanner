package tgbot

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/alex/tron-resource-scanner/internal/domain"
	"github.com/alex/tron-resource-scanner/internal/service"
)

type Bot struct {
	api     *tgbotapi.BotAPI
	scanner *service.Scanner
	admins  map[int64]struct{}
}

func New(token string, admins []int64, scanner *service.Scanner) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("create telegram bot: %w", err)
	}

	adminSet := make(map[int64]struct{}, len(admins))
	for _, id := range admins {
		adminSet[id] = struct{}{}
	}

	return &Bot{
		api:     api,
		scanner: scanner,
		admins:  adminSet,
	}, nil
}

func (b *Bot) Run(ctx context.Context) error {
	log.Printf("authorized on account %s", b.api.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case update, ok := <-updates:
			if !ok {
				return nil
			}
			if update.Message == nil || !update.Message.IsCommand() {
				continue
			}
			go b.handleCommand(ctx, update.Message)
		}
	}
}

func (b *Bot) handleCommand(ctx context.Context, msg *tgbotapi.Message) {
	if !b.isAdmin(msg.From.ID) {
		b.reply(msg.Chat.ID, "Access denied. This bot is restricted to admins.")
		return
	}

	switch msg.Command() {
	case "start", "help":
		b.reply(msg.Chat.ID, b.helpText())
	case "scan":
		b.handleScan(ctx, msg)
	default:
		b.reply(msg.Chat.ID, "Unknown command. Use /help for usage.")
	}
}

func (b *Bot) handleScan(ctx context.Context, msg *tgbotapi.Message) {
	args := strings.Fields(msg.CommandArguments())
	if len(args) != 2 {
		b.reply(msg.Chat.ID, "Usage: /scan <address> <duration>\nExample: /scan TLa2f6VPqDgRE67v1736s7bJ8Ray5wYjU7 1h")
		return
	}

	addressStr := args[0]
	duration, err := service.ParseDuration(args[1])
	if err != nil {
		b.reply(msg.Chat.ID, err.Error())
		return
	}

	status := tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("Scanning %s for the last %s...", addressStr, args[1]))
	sent, _ := b.api.Send(status)

	result, err := b.scanner.Scan(ctx, addressStr, duration)
	if err != nil {
		edit := tgbotapi.NewEditMessageText(msg.Chat.ID, sent.MessageID, fmt.Sprintf("Scan failed: %v", err))
		b.api.Send(edit)
		return
	}

	edit := tgbotapi.NewEditMessageText(msg.Chat.ID, sent.MessageID, formatScanResult(result, args[1]))
	b.api.Send(edit)
}

func (b *Bot) helpText() string {
	return strings.TrimSpace(`TRON Resource Delegation Scanner

Commands:
/scan <address> <duration> — scan delegations to an address
/help — show this message

Duration examples: 1m, 5m, 30m, 1h, 1d (max 1d)

Example:
/scan TLa2f6VPqDgRE67v1736s7bJ8Ray5wYjU7 1h`)
}

func (b *Bot) isAdmin(userID int64) bool {
	_, ok := b.admins[userID]
	return ok
}

func (b *Bot) reply(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.DisableWebPagePreview = true
	if _, err := b.api.Send(msg); err != nil {
		log.Printf("send message: %v", err)
	}
}

func formatScanResult(result *domain.ScanResult, durationLabel string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Scan results for %s\n", result.Address)
	fmt.Fprintf(&sb, "Period: %s (%s — %s UTC)\n\n",
		durationLabel,
		result.StartTime.Format(time.RFC3339),
		result.EndTime.Format(time.RFC3339),
	)

	if len(result.Records) == 0 {
		sb.WriteString("No resource delegations found.")
		return sb.String()
	}

	records := append([]domain.DelegationRecord(nil), result.Records...)
	sort.Slice(records, func(i, j int) bool {
		if records[i].Count != records[j].Count {
			return records[i].Count > records[j].Count
		}
		if records[i].Delegator != records[j].Delegator {
			return records[i].Delegator < records[j].Delegator
		}
		return records[i].Resource < records[j].Resource
	})

	fmt.Fprintf(&sb, "Total delegations: %d\n\n", result.TotalCount)
	for _, r := range records {
		fmt.Fprintf(&sb, "• %s → %s × %d\n", r.Delegator, r.Resource, r.Count)
	}
	return sb.String()
}
