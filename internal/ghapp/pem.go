package ghapp

import "encoding/pem"

type pemBlock struct {
	kind  string
	bytes []byte
}

// decodePEM returns the next private key block and the rest of data.
func decodePEM(data []byte) (*pemBlock, []byte) {
	for {
		b, rest := pem.Decode(data)
		if b == nil {
			return nil, nil
		}
		data = rest
		switch b.Type {
		case "RSA PRIVATE KEY", "PRIVATE KEY", "EC PRIVATE KEY":
			return &pemBlock{b.Type, b.Bytes}, rest
		}
	}
}
