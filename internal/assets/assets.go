package assets

import (
	"bytes"
	_ "embed"
)

var (
	//go:embed files/avatar.png
	avatar []byte

	//go:embed files/cross-request.zip
	crossRequestZip []byte
)

func Avatar() ([]byte, string) {
	return bytes.Clone(avatar), "image/png"
}

func CrossRequestZip() []byte {
	return bytes.Clone(crossRequestZip)
}
