package main

import (
	"encoding/json"
	"log"
	"sync"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

type broadcastRequestBody struct {
	Type    string `json:"type"`
	Message int    `json:"message"`
}

type broadcastResponseBody struct {
	Type string `json:"type"`
}

type readRequestBody struct {
	Type string `json:"type"`
}

type readResponseBody struct {
	Type     string `json:"type"`
	Messages []int  `json:"messages"`
}

type topologyRequestBody struct {
	Type     string              `json:"type"`
	Topology map[string][]string `json:"topology"`
}

type topologyResponseBody struct {
	Type string `json:"type"`
}

func main() {
	node := maelstrom.NewNode()

	var messages []int
	var rwLock sync.RWMutex

	node.Handle("broadcast", func(msg maelstrom.Message) error {
		var req broadcastRequestBody
		if err := json.Unmarshal(msg.Body, &req); err != nil {
			return maelstrom.NewRPCError(maelstrom.MalformedRequest, err.Error())
		}

		rwLock.Lock()
		messages = append(messages, req.Message)
		rwLock.Unlock()

		return node.Reply(msg, broadcastResponseBody{
			Type: "broadcast_ok",
		})
	})

	node.Handle("read", func(msg maelstrom.Message) error {
		var req readRequestBody
		if err := json.Unmarshal(msg.Body, &req); err != nil {
			return maelstrom.NewRPCError(maelstrom.MalformedRequest, err.Error())
		}

		rwLock.RLock()
		messagesCopy := make([]int, len(messages))
		copy(messagesCopy, messages)
		rwLock.RUnlock()

		return node.Reply(msg, readResponseBody{
			Type:     "read_ok",
			Messages: messagesCopy,
		})
	})

	node.Handle("topology", func(msg maelstrom.Message) error {
		var req topologyRequestBody
		if err := json.Unmarshal(msg.Body, &req); err != nil {
			return maelstrom.NewRPCError(maelstrom.MalformedRequest, err.Error())
		}

		return node.Reply(msg, topologyResponseBody{
			Type: "topology_ok",
		})
	})

	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
}
