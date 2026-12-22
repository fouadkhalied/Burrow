package message

const (
	TypeTransport = 4
	HeaderSize    = 16
	MinSize       = 32
)

type Transport struct {
	ReceiverIndex uint32
	Counter       uint64
	Payload       []byte // ciphertext + tag
}

func ParseTransport(b []byte) (Transport, error)

