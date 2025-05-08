package hub

type Message struct {
	Group  string
	Role   string
	UserID uint64
	Data   []byte
}
