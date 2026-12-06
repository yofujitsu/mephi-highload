package utils

import (
	"log"
	"os"
	"sync/atomic"
)

type auditEvent struct {
	action string
	userID int
}

type notifyEvent struct {
	event  string
	userID int
}

var (
	auditCh     = make(chan auditEvent, 4096)
	notifyCh    = make(chan notifyEvent, 4096)
	errorCh     = make(chan string, 1024)
	droppedLogs atomic.Uint64
	auditLogger = log.New(os.Stdout, "[AUDIT] ", log.LstdFlags|log.Lmicroseconds)
	notifLogger = log.New(os.Stdout, "[NOTIFY] ", log.LstdFlags|log.Lmicroseconds)
	errLogger   = log.New(os.Stderr, "[ERROR] ", log.LstdFlags|log.Lmicroseconds)
)

func init() {
	// Background workers process queued audit logs, notifications, and errors
	// without spawning unbounded goroutines under high load.
	go func() {
		for ev := range auditCh {
			auditLogger.Printf("action=%s user_id=%d", ev.action, ev.userID)
		}
	}()
	go func() {
		for ev := range notifyCh {
			notifLogger.Printf("event=%s user_id=%d", ev.event, ev.userID)
		}
	}()
	go func() {
		for msg := range errorCh {
			errLogger.Print(msg)
		}
	}()
}

// LogUserAction enqueues an asynchronous audit log entry for a user operation.
func LogUserAction(action string, userID int) {
	select {
	case auditCh <- auditEvent{action: action, userID: userID}:
	default:
		droppedLogs.Add(1)
	}
}

// SendNotification enqueues an asynchronous notification for a user event.
func SendNotification(event string, userID int) {
	select {
	case notifyCh <- notifyEvent{event: event, userID: userID}:
	default:
		droppedLogs.Add(1)
	}
}

// LogError enqueues an asynchronous error log entry.
func LogError(context string, err error) {
	if err == nil {
		return
	}
	select {
	case errorCh <- context + ": " + err.Error():
	default:
		droppedLogs.Add(1)
	}
}

// DroppedLogCount returns the number of async log events dropped due to full buffers.
func DroppedLogCount() uint64 {
	return droppedLogs.Load()
}
