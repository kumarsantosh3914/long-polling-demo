package queue

import (
	"LongPolling/models"
	"sync"
	"time"
)

type MessageQueue struct {
	messages      []models.Message
	mu            sync.RWMutex
	nextID        int
	notifyChannel chan struct{} // Channel to notify waiting clients about new messages
}

// NewMessageQueue creates a new message queue
func NewMessageQueue() *MessageQueue {
	return &MessageQueue{
		messages:      make([]models.Message, 0),
		nextID:        1,
		notifyChannel: make(chan struct{}, 10), // Buffered channel
	}
}

// Add new messages and notifies waiting clients
func (mq *MessageQueue) AddMessage(content string) models.Message {
	mq.mu.Lock()
	defer mq.mu.Unlock()

	msg := models.Message{
		ID:        mq.nextID,
		Content:   content,
		Timestamp: time.Now(),
	}
	mq.messages = append(mq.messages, msg)
	mq.nextID++

	// Notifiy all waiting clients (non-blocking)
	select {
	case mq.notifyChannel <- struct{}{}:
	default:
	}

	return msg
}

// return messages after the given ID
func (mq *MessageQueue) GetMessagesSince(lastID int) []models.Message {
	mq.mu.RLock()
	defer mq.mu.RUnlock()

	result := make([]models.Message, 0)
	for _, msg := range mq.messages {
		if msg.ID > lastID {
			result = append(result, msg)
		}
	}

	return result
}

// returns the notification channel
func (mq *MessageQueue) GetNotifyChannel() <-chan struct{} {
	return mq.notifyChannel
}
