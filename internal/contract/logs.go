package contract

type Record struct {
	Sequence uint64 `json:"sequence"`
	Detail   string `json:"detail"`
}

// LogStream reads one log record at a time and must be closed by its caller.
type LogStream interface {
	Next() (Record, error)
	Close() error
}
