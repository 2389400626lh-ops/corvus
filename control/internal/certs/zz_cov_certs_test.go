package certs

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makePair(t *testing.T, tpl *x509.Certificate) (certPEM, keyPEM []byte) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if tpl.SerialNumber == nil {
		tpl.SerialNumber = big.NewInt(1)
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	kb, _ := x509.MarshalPKCS8PrivateKey(key)
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kb})
}

func TestCovEnsureSelfSigned(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "default")
	if err := EnsureSelfSigned(dir, "corvus.local", []string{"corvus.local", "192.0.2.10", "::1"}); err != nil {
		t.Fatal(err)
	}
	cp, _ := os.ReadFile(filepath.Join(dir, "fullchain.pem"))
	kp, _ := os.ReadFile(filepath.Join(dir, "privkey.pem"))
	info, err := Parse(cp, kp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(info.Domains, ",") != "corvus.local,192.0.2.10,::1" {
		t.Fatalf("domains = %v", info.Domains)
	}
	if time.Until(info.NotAfter) < 9*365*24*time.Hour {
		t.Fatalf("self-signed validity too short: %v", info.NotAfter)
	}
	blk, _ := pem.Decode(cp)
	c, _ := x509.ParseCertificate(blk.Bytes)
	if c.Subject.CommonName != "corvus.local" || c.Subject.Organization[0] != "Corvus" || len(c.IPAddresses) != 2 {
		t.Fatalf("subject/IPs: %v %v", c.Subject, c.IPAddresses)
	}
	// an existing pair that covers the hosts is kept (also when a host was removed)
	if err := EnsureSelfSigned(dir, "corvus.local", []string{"CORVUS.local", "::1"}); err != nil {
		t.Fatal(err)
	}
	if cp2, _ := os.ReadFile(filepath.Join(dir, "fullchain.pem")); !bytes.Equal(cp, cp2) {
		t.Fatal("existing certificate must not be replaced")
	}
	// a host added later (CORVUS_ADMIN_HOSTS) replaces it with one that covers all hosts
	if err := EnsureSelfSigned(dir, "corvus.local", []string{"corvus.local", "192.0.2.10", "::1", "corvus.example.com", "203.0.113.10"}); err != nil {
		t.Fatal(err)
	}
	cp3, _ := os.ReadFile(filepath.Join(dir, "fullchain.pem"))
	kp3, _ := os.ReadFile(filepath.Join(dir, "privkey.pem"))
	info, err = Parse(cp3, kp3)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(info.Domains, ",") != "corvus.local,corvus.example.com,192.0.2.10,::1,203.0.113.10" {
		t.Fatalf("domains after adding hosts = %v", info.Domains)
	}
	// a certificate Corvus did not generate is never replaced
	own := filepath.Join(t.TempDir(), "own")
	ucp, ukp := makePair(t, &x509.Certificate{Subject: pkix.Name{CommonName: "corvus.local"}, DNSNames: []string{"corvus.local"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)})
	if err := Write(own, ucp, ukp); err != nil {
		t.Fatal(err)
	}
	if err := EnsureSelfSigned(own, "corvus.local", []string{"corvus.local", "corvus.example.com"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(own, "fullchain.pem")); !bytes.Equal(got, ucp) {
		t.Fatal("a user-provided certificate must not be replaced")
	}
	// a directory that cannot be created
	f := filepath.Join(t.TempDir(), "file")
	_ = os.WriteFile(f, nil, 0o600)
	if err := EnsureSelfSigned(filepath.Join(f, "sub"), "x", nil); err == nil {
		t.Fatal("unwritable directory must fail")
	}
}

func TestCovParse(t *testing.T) {
	now := time.Now()
	cp, kp := makePair(t, &x509.Certificate{Subject: pkix.Name{CommonName: "cn.example"}, DNSNames: []string{"WWW.Example.COM"},
		IPAddresses: []net.IP{net.ParseIP("2001:DB8::1")}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)})
	info, err := Parse(cp, kp)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(info.Domains, ",") != "www.example.com,2001:db8::1" || info.NotAfter.Location() != time.UTC {
		t.Fatalf("info = %+v", info)
	}

	// no SANs: the common name is used
	cp2, kp2 := makePair(t, &x509.Certificate{Subject: pkix.Name{CommonName: "Legacy.Example"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)})
	if info, err := Parse(cp2, kp2); err != nil || len(info.Domains) != 1 || info.Domains[0] != "legacy.example" {
		t.Fatalf("CN fallback: %+v %v", info, err)
	}
	// neither SANs nor CN: no domains
	cp3, kp3 := makePair(t, &x509.Certificate{NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)})
	if info, err := Parse(cp3, kp3); err != nil || len(info.Domains) != 0 {
		t.Fatalf("no names: %+v %v", info, err)
	}

	wantField := func(name string, err error, field, text string) {
		t.Helper()
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != field || !strings.Contains(err.Error(), text) {
			t.Errorf("%s: got %#v, want field %s with %q", name, err, field, text)
		}
	}
	wantField("mismatched pair", parseErr(cp, kp2), "private_key", "does not belong to the first certificate")

	// a chain in the wrong order: the intermediate first, the server certificate second
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "Example CA"}, IsCA: true,
		BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)}
	caDER, _ := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
	ca, _ := x509.ParseCertificate(caDER)
	leafKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	leafDER, _ := x509.CreateCertificate(rand.Reader, &x509.Certificate{SerialNumber: big.NewInt(3), DNSNames: []string{"chain.example"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)}, ca, &leafKey.PublicKey, caKey)
	leafKB, _ := x509.MarshalPKCS8PrivateKey(leafKey)
	leafPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	leafKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: leafKB})
	if info, err := Parse(append(append([]byte{}, leafPEM...), caPEM...), leafKeyPEM); err != nil || info.Domains[0] != "chain.example" {
		t.Fatalf("chain in order: %+v %v", info, err)
	}
	wantField("reversed chain", parseErr(append(append([]byte{}, caPEM...), leafPEM...), leafKeyPEM), "certificate",
		"belongs to certificate 2 of the chain, not to the first one; put the server certificate first")

	// a key with a passphrase: PKCS#8 and PKCS#1 with a Proc-Type header
	encrypted := pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("not a key")})
	wantField("encrypted PKCS#8 key", parseErr(cp, encrypted), "private_key", "openssl pkey -in key.pem -out key-nopass.pem")
	procType := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: []byte("not a key"),
		Headers: map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": "AES-256-CBC,00000000000000000000000000000000"}})
	wantField("encrypted PKCS#1 key", parseErr(cp, procType), "private_key", "protected by a passphrase")

	// an empty key box, something that is not PEM, and the certificate pasted as the key
	wantField("empty key", parseErr(cp, nil), "private_key", "no private key found; paste the private key, including its -----BEGIN")
	wantField("junk key", parseErr(cp, []byte("junk")), "private_key", "no private key found")
	wantField("certificate as key", parseErr(cp, cp), "private_key", "this is a certificate, not a private key; paste the private key")
	// a private key block that cannot be parsed
	wantField("unreadable key", parseErr(cp, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("x")})), "private_key",
		"the private key could not be read")
	// problems with the certificate box stay on the certificate
	wantField("no certificate", parseErr(nil, kp), "certificate", "do not form a valid pair")
	wantField("unreadable certificate", parseErr(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte("x")}), kp), "certificate",
		"do not form a valid pair")
	cpOld, kpOld := makePair(t, &x509.Certificate{DNSNames: []string{"old.example"}, NotBefore: now.Add(-48 * time.Hour), NotAfter: now.Add(-24 * time.Hour)})
	if _, err := Parse(cpOld, kpOld); err == nil || !strings.Contains(err.Error(), "expired on") {
		t.Fatalf("expired = %v", err)
	}
	wantField("large cert", parseErr(bytes.Repeat([]byte("a"), 256<<10+1), kp), "certificate", "too large")
	wantField("large key", parseErr(cp, bytes.Repeat([]byte("a"), 64<<10+1)), "private_key", "too large")
	wantField("junk", parseErr([]byte("junk"), []byte("junk")), "certificate", "do not form a valid pair")
}

// parseErr returns the error of Parse.
func parseErr(certPEM, keyPEM []byte) error {
	_, err := Parse(certPEM, keyPEM)
	return err
}

func TestCovWriteErrors(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file")
	_ = os.WriteFile(f, nil, 0o600)
	if err := Write(filepath.Join(f, "sub"), []byte("c"), []byte("k")); err == nil {
		t.Fatal("directory below a file must fail")
	}
	// a directory where the temporary file should go makes the write fail
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "fullchain.pem.tmp"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, []byte("c"), []byte("k")); err == nil {
		t.Fatal("blocked temp file must fail")
	}
	// a directory in place of the final key file makes the rename fail
	dir2 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir2, "privkey.pem", "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir2, []byte("c"), []byte("k")); err == nil {
		t.Fatal("blocked rename must fail")
	}
	if st, err := os.Stat(filepath.Join(dir2, "fullchain.pem")); err == nil {
		t.Fatalf("certificate must not be installed without its key: %v", st)
	}
}
