package mocknet

import (
	"crypto/x509"
	"encoding/pem"
)

func x509Pool(caPEM []byte) *x509.CertPool {
	pool := x509.NewCertPool()
	rest := caPEM
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		c, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			continue
		}
		pool.AddCert(c)
	}
	return pool
}
