package notify

import (
	"context"
	"fmt"
	"log/slog"
)

type Message struct {
	Subject  string
	Body     string
	HTMLBody string
	Link     string
}

type Notifier interface {
	Send(ctx context.Context, email, name string, msg Message) error
	Channel() string
}

// Dispatcher routes a message to the appropriate notifier based on channel preference,
// falling back to email if the preferred channel is unavailable.
type Dispatcher struct {
	notifiers map[string]Notifier
	email     Notifier
}

func NewDispatcher(notifiers ...Notifier) *Dispatcher {
	d := &Dispatcher{
		notifiers: make(map[string]Notifier),
	}
	for _, n := range notifiers {
		d.notifiers[n.Channel()] = n
		if n.Channel() == "email" {
			d.email = n
		}
	}
	return d
}

func (d *Dispatcher) Send(ctx context.Context, channel, email, name string, msg Message) error {
	n, ok := d.notifiers[channel]
	if !ok {
		if d.email == nil {
			return fmt.Errorf("no notifier configured for channel %q and no email fallback", channel)
		}
		slog.WarnContext(ctx, "preferred channel unavailable, falling back to email",
			"preferred", channel, "recipient", email)
		return d.email.Send(ctx, email, name, msg)
	}
	if err := n.Send(ctx, email, name, msg); err != nil {
		slog.WarnContext(ctx, "send failed, falling back to email",
			"channel", channel, "err", err, "recipient", email)
		if d.email != nil && channel != "email" {
			return d.email.Send(ctx, email, name, msg)
		}
		return err
	}
	return nil
}
