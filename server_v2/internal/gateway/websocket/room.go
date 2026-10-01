package websocket

type LiveRoom struct {
	ID      int64
	Name    string
	clients map[*Client]bool
}

func NewLiveRoom(id int64, name string) *LiveRoom {
	return &LiveRoom{
		ID:      id,
		Name:    name,
		clients: make(map[*Client]bool),
	}
}
