//go:build ignore

// Spike for spec 003 Step 0. Throwaway: it never touches the repo or site/.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

const taskQueue = "spike"

var out = envOr("SPIKE_OUT", "/tmp/temporal-spike/out")

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func appendLine(name, line string) {
	os.MkdirAll(out, 0o755)
	f, err := os.OpenFile(filepath.Join(out, name), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339Nano), line)
	f.Close()
}

// Acts stands in for the Activities of the spec. Inputs are source and hash only.
type Acts struct{}

func (Acts) Draft(ctx context.Context, src string) (string, error) {
	appendLine("draft.log", src)
	return "hash-" + src, nil
}
func (Acts) Remind(ctx context.Context, src string) error {
	appendLine("remind.log", src)
	return nil
}
func (Acts) Publish(ctx context.Context, src, hash string) error {
	appendLine("publish.log", src+" "+hash)
	return nil
}
func (Acts) Measure(ctx context.Context, id, deadline string) error {
	appendLine("measure.log", id+" deadline="+deadline)
	return nil
}
func (Acts) Note(ctx context.Context, id, text string) error {
	appendLine("note.log", id+" "+text)
	return nil
}

// secrets are read at run time and never printed or written to a file.
func secrets() []string {
	home, _ := os.UserHomeDir()
	return []string{os.Getenv("SPIKE_SECRET"), os.Getenv("SPIKE_EMAIL"), os.Getenv("SPIKE_NAME"), home}
}

// SafeFail is the designed behaviour: detail stays local, the error is a fixed category.
func (Acts) SafeFail(ctx context.Context, src string) error {
	s := secrets()
	local := fmt.Errorf("draft of %s failed: secret=%s email=%s name=%s home=%s", src, s[0], s[1], s[2], s[3])
	appendLine("local-errors.log", fmt.Sprint(len(local.Error()), " bytes of detail logged locally"))
	return temporal.NewNonRetryableApplicationError("draft failed", "DraftFailed", nil)
}

// NaiveFail is the existing pattern (decisions.go:213, accept.go:169): wrap and return.
func (Acts) NaiveFail(ctx context.Context, src string) error {
	s := secrets()
	return fmt.Errorf("draft of %s failed: secret=%s email=%s name=%s home=%s", src, s[0], s[1], s[2], s[3])
}

// Echo takes private text as an input: a control that must be found.
func (Acts) Echo(ctx context.Context, text string) error { return nil }

func opts(ctx workflow.Context) workflow.Context {
	return workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3},
	})
}

// SmallFlow: draft, wait for the published signal with a reminder timer, publish, end.
func SmallFlow(ctx workflow.Context, src string, remindSec int) (string, error) {
	ctx = opts(ctx)
	var hash string
	if err := workflow.ExecuteActivity(ctx, "Draft", src).Get(ctx, &hash); err != nil {
		return "", err
	}
	sig := workflow.GetSignalChannel(ctx, "published")
	for {
		tctx, cancel := workflow.WithCancel(ctx)
		timer := workflow.NewTimer(tctx, time.Duration(remindSec)*time.Second)
		var got string
		done := false
		sel := workflow.NewSelector(ctx)
		sel.AddReceive(sig, func(c workflow.ReceiveChannel, _ bool) { c.Receive(ctx, &got); done = true })
		sel.AddFuture(timer, func(f workflow.Future) {
			if f.Get(tctx, nil) == nil {
				_ = workflow.ExecuteActivity(ctx, "Remind", src).Get(ctx, nil)
			}
		})
		sel.Select(ctx)
		cancel()
		if done && got == hash {
			break
		}
	}
	if err := workflow.ExecuteActivity(ctx, "Publish", src, hash).Get(ctx, nil); err != nil {
		return "", err
	}
	return "published", nil
}

// LoopFlow: measure n times on a fixed deadline, handling note and close signals.
func LoopFlow(ctx workflow.Context, id string, n, intervalSec int) (string, error) {
	ctx = opts(ctx)
	interval := time.Duration(intervalSec) * time.Second
	deadline := workflow.Now(ctx).Add(interval)
	note := workflow.GetSignalChannel(ctx, "note")
	closeCh := workflow.GetSignalChannel(ctx, "close")
	closed := false
	for i := 0; i < n && !closed; i++ {
		for !closed && workflow.Now(ctx).Before(deadline) {
			tctx, cancel := workflow.WithCancel(ctx)
			timer := workflow.NewTimer(tctx, deadline.Sub(workflow.Now(ctx)))
			sel := workflow.NewSelector(ctx)
			sel.AddReceive(note, func(c workflow.ReceiveChannel, _ bool) {
				var t string
				c.Receive(ctx, &t)
				_ = workflow.ExecuteActivity(ctx, "Note", id, t).Get(ctx, nil)
			})
			sel.AddReceive(closeCh, func(c workflow.ReceiveChannel, _ bool) { c.Receive(ctx, nil); closed = true })
			sel.AddFuture(timer, func(workflow.Future) {})
			sel.Select(ctx)
			cancel()
		}
		if closed {
			break
		}
		if err := workflow.ExecuteActivity(ctx, "Measure", id, deadline.Format(time.RFC3339Nano)).Get(ctx, nil); err != nil {
			return "", err
		}
		deadline = deadline.Add(interval)
		for !deadline.After(workflow.Now(ctx)) { // missed deadlines (suspend): skip to the next future one
			deadline = deadline.Add(interval)
		}
	}
	if closed {
		return "closed", nil
	}
	return "window-ended", nil
}

// MeasureOnce is what a Schedule starts.
func MeasureOnce(ctx workflow.Context, id string) error {
	return workflow.ExecuteActivity(opts(ctx), "Measure", id, workflow.Now(ctx).Format(time.RFC3339Nano)).Get(ctx, nil)
}

// Probe runs one H5 case: safe, naive or input.
func Probe(ctx workflow.Context, kind, src string) error {
	ctx = opts(ctx)
	switch kind {
	case "safe":
		return workflow.ExecuteActivity(ctx, "SafeFail", src).Get(ctx, nil)
	case "naive":
		return workflow.ExecuteActivity(ctx, "NaiveFail", src).Get(ctx, nil)
	default: // input
		s := secrets()
		return workflow.ExecuteActivity(ctx, "Echo", s[0]+" "+s[1]+" "+s[2]+" "+s[3]).Get(ctx, nil)
	}
}

func main() {
	c, err := client.Dial(client.Options{HostPort: envOr("TEMPORAL_ADDR", "127.0.0.1:7233")})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	ctx := context.Background()
	a := os.Args[1:]
	if len(a) == 0 {
		log.Fatal("mode?")
	}
	atoi := func(s string) int { n, _ := strconv.Atoi(s); return n }
	start := func(id string, wf any, args ...any) {
		_, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{ID: id, TaskQueue: taskQueue}, wf, args...)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("started", id)
	}
	switch a[0] {
	case "worker":
		w := worker.New(c, taskQueue, worker.Options{})
		w.RegisterWorkflow(SmallFlow)
		w.RegisterWorkflow(LoopFlow)
		w.RegisterWorkflow(MeasureOnce)
		w.RegisterWorkflow(Probe)
		w.RegisterActivity(&Acts{})
		if err := w.Run(worker.InterruptCh()); err != nil {
			log.Fatal(err)
		}
	case "small": // small <id> <remindSec>
		start(a[1], SmallFlow, a[1], atoi(a[2]))
	case "loop": // loop <id> <n> <intervalSec>
		start(a[1], LoopFlow, a[1], atoi(a[2]), atoi(a[3]))
	case "probe": // probe <kind> <id>
		start(a[2], Probe, a[1], a[2])
	case "signal": // signal <id> <name> [value]
		var v any
		if len(a) > 3 {
			v = a[3]
		}
		if err := c.SignalWorkflow(ctx, a[1], "", a[2], v); err != nil {
			log.Fatal(err)
		}
		fmt.Println("signalled", a[1], a[2])
	case "schedule": // schedule <id> <everySec> <actions>
		h, err := c.ScheduleClient().Create(ctx, client.ScheduleOptions{
			ID:               a[1],
			Spec:             client.ScheduleSpec{Intervals: []client.ScheduleIntervalSpec{{Every: time.Duration(atoi(a[2])) * time.Second}}},
			Action:           &client.ScheduleWorkflowAction{ID: a[1] + "-run", Workflow: MeasureOnce, Args: []any{a[1]}, TaskQueue: taskQueue},
			RemainingActions: atoi(a[3]),
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("schedule", h.GetID())
	case "result": // result <id>
		var r any
		err := c.GetWorkflow(ctx, a[1], "").Get(ctx, &r)
		fmt.Printf("result %s: %v err=%v\n", a[1], r, err != nil)
	default:
		log.Fatal("unknown mode")
	}
}
