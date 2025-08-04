package stdio_proxy_binary

import (
	_ "embed"
	"fmt"
)

var (
	binBytes []byte
	binName  = "/bin/ssh2incus-stdio-proxy"
)

func BinName() string {
	return binName
}

func BinBytes(arch string) ([]byte, error) {
	switch arch {
	case "arm64", "aarch64", "amd64", "x86_64", "x64", "x86-64", "x86":
		return binBytes, nil
	default:
		return nil, fmt.Errorf("unsupported arch: %s", arch)
	}
}
