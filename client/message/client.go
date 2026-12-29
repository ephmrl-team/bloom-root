package message

import (
	"sync"

	"github.com/ephmrl-team/bloom-root/client/core"
)

type threadReachedState struct {
	top    bool
	bottom bool
}

type MessageClient struct {
	runtime *core.Runtime

	listenerMu              sync.RWMutex
	messagesListener        core.MessagesListener
	messagesSeenListener    core.MessagesSeenListener
	messagesDeletedListener core.MessagesDeletedListener
	sendMu                  sync.Mutex
	sendInflight            map[string]*inflightSend
	threadReached           map[int]threadReachedState
	threadReachedMu         sync.Mutex
}

func NewMessageClient(runtime *core.Runtime) *MessageClient {
	return &MessageClient{
		runtime:       runtime,
		sendInflight:  make(map[string]*inflightSend),
		threadReached: make(map[int]threadReachedState),
	}
}
