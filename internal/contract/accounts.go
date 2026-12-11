package contract

type UserChunk struct {
	Index uint64 `json:"index"`
	Last  bool   `json:"last"`
	Users []User `json:"users"`
}
