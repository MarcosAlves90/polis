package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type heldPresentationSink struct {
	started chan string
	release <-chan struct{}
}

func (s heldPresentationSink) Write(p []byte) (int, error) {
	s.started <- string(p)
	<-s.release
	return len(p), nil
}

func receivePresentationWrite(t *testing.T, started <-chan string) string {
	t.Helper()
	select {
	case record := <-started:
		return record
	case <-time.After(3 * time.Second):
		t.Fatal("destination never received initial write")
		return ""
	}
}

func requireBoundedClose(t *testing.T, closeSink func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		closeSink()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Close waited indefinitely for the destination")
	}
}

func TestIssue44PresentationAbandonsQueuedWritesAfterCloseTimeout(t *testing.T) {
	started := make(chan string, 4)
	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	q := newQueuedPresentationWriter(heldPresentationSink{started, release})
	_, _ = io.WriteString(q, "in flight")
	if got := receivePresentationWrite(t, started); got != "in flight" {
		t.Fatalf("initial write = %q", got)
	}
	_, _ = io.WriteString(q, "queued")
	requireBoundedClose(t, q.Close)
	if n, err := io.WriteString(q, "after close"); n != 0 || !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("Write after Close = (%d, %v)", n, err)
	}
	close(release)
	select {
	case <-q.done:
	case <-time.After(3 * time.Second):
		t.Fatal("delivery worker did not exit")
	}
	select {
	case record := <-started:
		t.Fatalf("queued write reached destination after Close: %q", record)
	default:
	}
}

func TestIssue44PresentationBufferIsBoundedWhileDestinationStalls(t *testing.T) {
	started := make(chan string, 4)
	release := make(chan struct{})
	q := newQueuedPresentationWriter(heldPresentationSink{started, release})
	defer q.Close()
	defer close(release)
	_, _ = io.WriteString(q, "in flight")
	receivePresentationWrite(t, started)

	record := bytes.Repeat([]byte{'a'}, 64*1024)
	rejected := 0
	for i := 0; i < 128; i++ {
		n, err := q.Write(record)
		switch {
		case n == len(record) && err == nil:
		case n == 0 && err != nil:
			rejected++
		default:
			t.Fatalf("partial record written: %d, %v", n, err)
		}
	}
	if rejected == 0 {
		t.Fatal("blocked destination admitted all 8 MiB without backpressure")
	}
}

func TestIssue44LiveAbandonsQueuedWritesAfterCloseTimeout(t *testing.T) {
	started := make(chan string, 4)
	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	reporter, err := newLiveReporter(true, "text", "", "", heldPresentationSink{started, release})
	if err != nil {
		t.Fatal(err)
	}
	reporter.Stage("first", "test", "")
	if got := receivePresentationWrite(t, started); !strings.Contains(got, "first") {
		t.Fatalf("initial write = %q", got)
	}
	reporter.Stage("queued", "test", "")
	requireBoundedClose(t, reporter.Close)
	close(release)
	select {
	case <-reporter.sinkDone:
	case <-time.After(3 * time.Second):
		t.Fatal("delivery worker did not exit")
	}
	select {
	case record := <-started:
		t.Fatalf("queued live write reached destination after Close: %q", record)
	default:
	}
}

func TestIssue44PresentationKeepsSequenceAcrossLiveAndProgressRecords(t *testing.T) {
	startLiveContext()
	defer clearLiveContext()
	var stderr bytes.Buffer
	presentation := newQueuedPresentationWriter(&stderr)
	w := &commandProgressWriter{out: presentation}
	reporter, err := newLiveReporter(true, "json", "", "", w)
	if err != nil {
		t.Fatal(err)
	}
	defer presentation.Close()
	defer reporter.Close()
	for i := 0; i < 70; i++ {
		reporter.Stage("stage", "test", "")
		writeProgress(w, "json", "progress", "test")
	}
	reporter.Close()
	presentation.Close()

	records := issue44LiveRecords(t, stderr.String())
	if len(records) != 140 {
		t.Fatalf("expected 140 records, got %d", len(records))
	}
	for i, rec := range records {
		if rec["sequence"] != float64(i+1) {
			t.Fatalf("out-of-order stream at offset %d: %v", i, rec)
		}
	}
}
