package protocol

import "google.golang.org/protobuf/proto"

func Marshal(message proto.Message) ([]byte, error) {
	payload, err := proto.Marshal(message)
	if err != nil {
		return nil, err
	}
	if len(payload) == 0 {
		return []byte{}, nil
	}
	return payload, nil
}

func Unmarshal(payload []byte, message proto.Message) error {
	return proto.Unmarshal(payload, message)
}
