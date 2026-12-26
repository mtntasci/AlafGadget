package cfgfixtures

import "crypto/tls"

func InsecureTLS() *tls.Config {
	return &tls.Config{InsecureSkipVerify: true}
}

const nodeBypass = "NODE_TLS_REJECT_UNAUTHORIZED=0"
