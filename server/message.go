package main

type IncomingMessage struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type OutgoingMessage struct {
	Type     string   `json:"type"`
	Username string   `json:"username"`
	Content  string   `json:"content,omitempty"`
	Users    []string `json:"users,omitempty"`
}
