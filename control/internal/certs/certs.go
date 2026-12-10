// Package certs manages certificate files on disk (default self-signed and uploaded).
package certs

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Info is what Corvus records about a certificate.
type Info struct {
	Domains  []string
	NotAfter time.Time
}

// EnsureSelfSigned creates dir/fullchain.pem + dir/privkey.pem if they do not exist. A
// self-signed pair Corvus generated earlier is replaced when it does not cover every one
// of hosts (names added to CORVUS_ADMIN_HOSTS later); any other certificate in dir is kept.
func EnsureSelfSigned(dir, commonName string, hosts []string) error {
	if data, err := os.ReadFile(filepath.Join(dir, "fullchain.pem")); err == nil {
		leaf := ownSelfSigned(data, commonName)
		if leaf == nil || coversHosts(leaf, hosts) {
			return nil
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	tpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: commonName, Organization: []string{"Corvus"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	for _, h := range hosts {
		if ip := net.ParseIP(h); ip != nil {
			tpl.IPAddresses = append(tpl.IPAddresses, ip)
		} else {
			tpl.DNSNames = append(tpl.DNSNames, h)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return err
	}
	kb, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	return Write(dir,
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kb}))
}

// ownSelfSigned returns the certificate in certPEM if it is one EnsureSelfSigned created.
func ownSelfSigned(certPEM []byte, commonName string) *x509.Certificate {
	blk, _ := pem.Decode(certPEM)
	if blk == nil || blk.Type != "CERTIFICATE" {
		return nil
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil || c.Subject.CommonName != commonName || len(c.Subject.Organization) != 1 ||
		c.Subject.Organization[0] != "Corvus" || !bytes.Equal(c.RawIssuer, c.RawSubject) ||
		c.CheckSignature(c.SignatureAlgorithm, c.RawTBSCertificate, c.Signature) != nil {
		return nil
	}
	return c
}

// coversHosts reports whether every host is one of the certificate's names or IPs.
func coversHosts(c *x509.Certificate, hosts []string) bool {
	for _, h := range hosts {
		found := false
		if ip := net.ParseIP(h); ip != nil {
			for _, cip := range c.IPAddresses {
				found = found || cip.Equal(ip)
			}
		} else {
			for _, n := range c.DNSNames {
				found = found || strings.EqualFold(n, h)
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// FieldError is a Parse error about one box of the upload form: "certificate" or
// "private_key".
type FieldError struct {
	Field string
	Msg   string
}

func (e *FieldError) Error() string { return e.Msg }

// pasteKey ends the messages for a private key box that holds no usable key.
const pasteKey = "paste the private key, including its -----BEGIN ... PRIVATE KEY----- and -----END ... PRIVATE KEY----- lines"

// Parse validates an uploaded PEM certificate chain and private key. Errors about the
// certificate or the key are *FieldError values that say what to change.
func Parse(certPEM, keyPEM []byte) (*Info, error) {
	if len(certPEM) > 256<<10 {
		return nil, &FieldError{"certificate", "certificate or key is too large"}
	}
	if len(keyPEM) > 64<<10 {
		return nil, &FieldError{"private_key", "certificate or key is too large"}
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, pairError(certPEM, keyPEM, err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return nil, err
	}
	if time.Now().After(leaf.NotAfter) {
		return nil, fmt.Errorf("certificate expired on %s", leaf.NotAfter.Format(time.DateOnly))
	}
	domains := append([]string{}, leaf.DNSNames...)
	for _, ip := range leaf.IPAddresses {
		domains = append(domains, ip.String())
	}
	if len(domains) == 0 && leaf.Subject.CommonName != "" {
		domains = []string{leaf.Subject.CommonName}
	}
	for i := range domains {
		domains[i] = strings.ToLower(domains[i])
	}
	return &Info{Domains: domains, NotAfter: leaf.NotAfter.UTC()}, nil
}

// pairError explains why tls.X509KeyPair refused certPEM and keyPEM, on the box that has
// to change. It looks at the PEM blocks the same way X509KeyPair does.
func pairError(certPEM, keyPEM []byte, err error) error {
	var chain [][]byte
	for rest := certPEM; ; {
		var blk *pem.Block
		if blk, rest = pem.Decode(rest); blk == nil {
			break
		}
		if blk.Type == "CERTIFICATE" {
			chain = append(chain, blk.Bytes)
		}
	}
	if len(chain) == 0 {
		return &FieldError{"certificate", "certificate and key do not form a valid pair: " + err.Error()}
	}
	if msg := keyProblem(keyPEM); msg != "" {
		return &FieldError{"private_key", msg}
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "does not match public key"):
		// tls.X509KeyPair compares the key only with the first certificate
		for i, der := range chain[1:] {
			one := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
			if _, e := tls.X509KeyPair(one, keyPEM); e == nil {
				return &FieldError{"certificate", fmt.Sprintf("the private key belongs to certificate %d of the chain, not to the first one; "+
					"put the server certificate first and the intermediate certificates after it", i+2)}
			}
		}
		return &FieldError{"private_key", "the private key does not belong to the first certificate; check that this key was created " +
			"for this certificate, and that the server certificate comes first with the chain after it"}
	case msg == "tls: failed to parse private key" || strings.Contains(msg, "unknown private key type"):
		return &FieldError{"private_key", "the private key could not be read (" + msg + "); check that the whole key was pasted"}
	}
	return &FieldError{"certificate", "certificate and key do not form a valid pair: " + msg}
}

// keyProblem explains a private key box without a key tls.X509KeyPair can use (empty, a
// certificate, or a key with a passphrase), or returns "".
func keyProblem(keyPEM []byte) string {
	sawCert := false
	for rest := keyPEM; ; {
		var blk *pem.Block
		if blk, rest = pem.Decode(rest); blk == nil {
			break
		}
		if blk.Type == "PRIVATE KEY" || strings.HasSuffix(blk.Type, " PRIVATE KEY") {
			if blk.Type == "ENCRYPTED PRIVATE KEY" || strings.HasPrefix(blk.Headers["Proc-Type"], "4,ENCRYPTED") {
				return "the private key is protected by a passphrase; remove it first, for example with " +
					"openssl pkey -in key.pem -out key-nopass.pem, and paste the key without a passphrase"
			}
			return ""
		}
		sawCert = sawCert || blk.Type == "CERTIFICATE"
	}
	if sawCert {
		return "this is a certificate, not a private key; " + pasteKey
	}
	return "no private key found; " + pasteKey
}

// Write stores the pair; the private key is only readable by the owner. Both files are
// written under temporary names first and then renamed, so a reload or config test never
// sees a new certificate next to the old key (or a half-written file).
func Write(dir string, certPEM, keyPEM []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	files := []struct {
		name string
		data []byte
		mode os.FileMode
	}{{"fullchain.pem", certPEM, 0o644}, {"privkey.pem", keyPEM, 0o600}}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f.name+".tmp"), f.data, f.mode); err != nil {
			return err
		}
	}
	// both renames happen right after each other; a crash while writing leaves the old pair
	for _, name := range []string{"privkey.pem", "fullchain.pem"} {
		if err := os.Rename(filepath.Join(dir, name+".tmp"), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}
