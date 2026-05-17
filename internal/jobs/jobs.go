package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// PollExpiryArgs are the arguments for the poll expiry job.
type PollExpiryArgs struct{}

func (PollExpiryArgs) Kind() string { return "poll_expiry" }

// PollExpiryWorker marks expired polls and notifies coordinators.
type PollExpiryWorker struct {
	river.WorkerDefaults[PollExpiryArgs]
}

func (w *PollExpiryWorker) Work(ctx context.Context, _ *river.Job[PollExpiryArgs]) error {
	slog.InfoContext(ctx, "poll expiry job running")
	// TODO: implement — query expired polls, update status, notify coordinator
	return nil
}

// ReminderArgs are the arguments for the reminder job.
type ReminderArgs struct{}

func (ReminderArgs) Kind() string { return "reminder" }

// ReminderWorker sends reminders to instructors who haven't responded.
type ReminderWorker struct {
	river.WorkerDefaults[ReminderArgs]
}

func (w *ReminderWorker) Work(ctx context.Context, _ *river.Job[ReminderArgs]) error {
	slog.InfoContext(ctx, "reminder job running")
	// TODO: implement — find polls expiring within 24h with no response, send reminders
	return nil
}
