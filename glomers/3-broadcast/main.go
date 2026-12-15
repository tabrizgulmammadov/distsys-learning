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
	MsgID   int    `json:"msg_id,omitempty"`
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

	messages := map[int]struct{}{}
	var neighbors []string
	var rwLock sync.RWMutex

	node.Handle("broadcast", func(msg maelstrom.Message) error {
		var req broadcastRequestBody
		if err := json.Unmarshal(msg.Body, &req); err != nil {
			return maelstrom.NewRPCError(maelstrom.MalformedRequest, err.Error())
		}

		rwLock.Lock()
		_, seen := messages[req.Message]
		messages[req.Message] = struct{}{}
		targets := neighbors
		rwLock.Unlock()

		if !seen {
			for _, dest := range targets {
				if dest == msg.Src {
					continue
				}
				if err := node.Send(dest, broadcastRequestBody{Type: "broadcast", Message: req.Message}); err != nil {
					return err
				}
			}
		}

		// A Send from a node has no msg_id:
		if req.MsgID == 0 {
			return nil
		}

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
		messagesCopy := make([]int, 0, len(messages))
		for m := range messages {
			messagesCopy = append(messagesCopy, m)
		}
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

		rwLock.Lock()
		neighbors = req.Topology[node.ID()]
		rwLock.Unlock()

		return node.Reply(msg, topologyResponseBody{
			Type: "topology_ok",
		})
	})

	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
}
