package notifications

import (
	"context"
	"fmt"
	"log/slog"
	stdhttp "net/http"
	"strings"
	"time"

	"github.com/nikoksr/notify"
	"github.com/nikoksr/notify/service/http"
)

type Status string

const (
	StatusSuccess Status = "success"
	StatusFailure Status = "failure"
)

// defaultSendTimeout limits how long a notifier group may take to deliver one notification.
const defaultSendTimeout = 30 * time.Second

type NotificationManager struct {
	FailureNotifier *notify.Notify
	AllNotifier     *notify.Notify
	Logger          *slog.Logger
	// SendTimeout applies to each notifier group separately.
	SendTimeout time.Duration
}

// send delivers a notification with its own deadline, so that an expired workflow
// cannot cancel it and an unresponsive webhook cannot block the workflow.
func (nm *NotificationManager) send(ctx context.Context, notifier *notify.Notify, subject, message string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), nm.SendTimeout)
	defer cancel()
	return notifier.Send(ctx, subject, message)
}

func (nm *NotificationManager) Dispatch(
	ctx context.Context,
	status Status,
	subject string,
	message string,
) {
	switch status {
	case StatusSuccess:
		nm.Logger.Debug("Notification Type: Success", slog.String("message", message))
		if err := nm.send(ctx, nm.AllNotifier, subject, message); err != nil {
			nm.Logger.Error("Failed to send success notification", slog.String("error", err.Error()))
		}
	case StatusFailure:
		nm.Logger.Error("Notification Type: Failure", slog.String("message", message))
		if err := nm.send(ctx, nm.FailureNotifier, subject, message); err != nil {
			nm.Logger.Error("Failed to send failure notification", slog.String("error", err.Error()))
		}
		if err := nm.send(ctx, nm.AllNotifier, subject, message); err != nil {
			nm.Logger.Error("Failed to send failure notification", slog.String("error", err.Error()))
		}
	default:
		nm.Logger.Error("Unknown status", slog.String("status", string(status)), slog.String("message", message))
	}
}

func NewNotificationManager(targets []NotificationTarget, logger *slog.Logger) *NotificationManager {
	failureHooks := http.New()
	allHooks := http.New()

	for _, target := range targets {
		if err := target.ValidateURL(); err != nil {
			logger.Warn("Skipping invalid notification URL", "url", target.URL, "error", err)
			continue
		}
		wh := &http.Webhook{
			ContentType: "application/json; charset=utf-8",
			Header:      stdhttp.Header{},
			Method:      stdhttp.MethodPost,
			URL:         target.URL,
		}

		if strings.Contains(target.URL, "discord.com/api/webhooks") {
			wh.BuildPayload = func(subject, message string) any {
				return map[string]string{
					"content": fmt.Sprintf("**%s**\n```json\n%s\n```", subject, message),
				}
			}
		} else if strings.Contains(target.URL, "hooks.slack.com/services") {
			wh.BuildPayload = func(subject, message string) any {
				return map[string]string{
					"text": fmt.Sprintf("*%s*\n```\n%s\n```", subject, message),
				}
			}
		} else {
			wh.BuildPayload = func(subject, message string) any {
				// The default payload format for nikoksr/notify HTTP service
				return map[string]string{
					"subject": subject,
					"message": message,
				}
			}
		}

		if target.NotifySuccess {
			allHooks.AddReceivers(wh)
		} else {
			failureHooks.AddReceivers(wh)
		}
	}

	nm := &NotificationManager{
		FailureNotifier: notify.NewWithServices(failureHooks),
		AllNotifier:     notify.NewWithServices(allHooks),
		Logger:          logger,
		SendTimeout:     defaultSendTimeout,
	}

	return nm
}
