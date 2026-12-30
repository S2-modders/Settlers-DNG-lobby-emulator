package lobby

import (
	"s2dnglobby/config"
	"slices"
	"sync"
	"time"
)

type ChatMessage struct {
	Timestamp time.Time
	Uid       uint32
	Message   string
}

var messages = make([]ChatMessage, 0, config.CHATHISTORY_LENGTH)
var messageLock sync.RWMutex

func AddMessage(id uint32, msg string) {
	messageLock.Lock()
	defer messageLock.Unlock()

	if len(messages) >= config.CHATHISTORY_LENGTH {
		messages = slices.Delete(messages, 0, 1)
	}

	messages = append(messages, ChatMessage{
		Timestamp: time.Now(),
		Uid:       id,
		Message:   msg,
	})
}

func GetAllMessages() []ChatMessage {
	return messages
}

func cleanupMessages() {
	messageLock.Lock()
	defer messageLock.Unlock()

	messages = slices.DeleteFunc(messages, func(msg ChatMessage) bool {
		return time.Since(msg.Timestamp) > config.CHATHISTORY_AGE*time.Hour
	})
}

// cleans up old messages
func messageCleaner() {
	for {
		time.Sleep(15 * time.Minute)
		log.Infoln("Run message cleaner")
		cleanupMessages()
	}
}
