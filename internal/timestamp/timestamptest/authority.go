// Package timestamptest is a timestamp authority for tests: its own root
// certificate, and tokens at whatever time the test says.
package timestamptest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"time"
)

// Authority issues timestamps.
type Authority struct {
	// Now is the time the next token says; time.Now when nil.
	Now func() time.Time
	// PEM is the root certificate, for a project to trust.
	PEM  string
	key  *ecdsa.PrivateKey
	leaf *x509.Certificate
}

// New makes an authority, valid from 2020 to 2060.
func New() (*Authority, error) {
	from, to := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2060, 1, 1, 0, 0, 0, 0, time.UTC)
	rootKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test timestamp root"}, NotBefore: from, NotAfter: to,
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, &rootKey.PublicKey, rootKey)
	if err != nil {
		return nil, err
	}
	// RFC 3161 has the purpose critical, which x509 writes only as an extra.
	purpose, err := asn1.Marshal([]asn1.ObjectIdentifier{{1, 3, 6, 1, 5, 5, 7, 3, 8}})
	if err != nil {
		return nil, err
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "Test timestamps"}, NotBefore: from, NotAfter: to,
		KeyUsage:        x509.KeyUsageDigitalSignature,
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 37}, Critical: true, Value: purpose}}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, root, &key.PublicKey, rootKey)
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParseCertificate(leafDER)
	if err != nil {
		return nil, err
	}
	return &Authority{PEM: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER})), key: key, leaf: parsed}, nil
}

var (
	oidData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidTST     = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 16, 1, 4}
	oidType    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 3}
	oidDigest  = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
	oidSigning = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 16, 2, 47}
	oidSHA     = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}
	oidECDSA   = asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 2}
	oidPolicy  = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 99999, 1}
)

type imprint struct {
	Alg  pkix.AlgorithmIdentifier
	Hash []byte
}

type attr struct {
	Type   asn1.ObjectIdentifier
	Values []asn1.RawValue `asn1:"set"`
}

// Token is a token over a SHA-256 hash at the time at, with nonce when it
// isn't nil.
func (a *Authority) Token(hash []byte, at time.Time, nonce *big.Int) ([]byte, error) {
	alg := pkix.AlgorithmIdentifier{Algorithm: oidSHA}
	info, err := asn1.Marshal(struct {
		Version int
		Policy  asn1.ObjectIdentifier
		Imprint imprint
		Serial  *big.Int
		GenTime time.Time `asn1:"generalized"`
		Nonce   *big.Int  `asn1:"optional"`
	}{1, oidPolicy, imprint{alg, hash}, big.NewInt(at.UnixNano()), at.UTC().Truncate(time.Second), nonce})
	if err != nil {
		return nil, err
	}
	raw := func(v any) asn1.RawValue { b, _ := asn1.Marshal(v); return asn1.RawValue{FullBytes: b} }
	digest := sha256.Sum256(info)
	// Which certificate signed, as RFC 3161 and RFC 5816 require: a
	// SigningCertificateV2 of one ESSCertIDv2, its hash SHA-256 by default.
	cert := sha256.Sum256(a.leaf.Raw)
	type certID struct{ Hash []byte }
	signing := struct{ Certs []certID }{[]certID{{cert[:]}}}
	attrs, err := asn1.MarshalWithParams([]attr{{oidType, []asn1.RawValue{raw(oidTST)}}, {oidDigest, []asn1.RawValue{raw(digest[:])}},
		{oidSigning, []asn1.RawValue{raw(signing)}}}, "set")
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(attrs)
	sig, err := ecdsa.SignASN1(rand.Reader, a.key, sum[:])
	if err != nil {
		return nil, err
	}
	tagged := append([]byte{0xA0}, attrs[1:]...)
	type signer struct {
		Version int
		SID     struct {
			Issuer asn1.RawValue
			Serial *big.Int
		}
		Digest pkix.AlgorithmIdentifier
		Attrs  asn1.RawValue
		SigAlg pkix.AlgorithmIdentifier
		Sig    []byte
	}
	si := signer{Version: 1, Digest: alg, Attrs: asn1.RawValue{FullBytes: tagged}, SigAlg: pkix.AlgorithmIdentifier{Algorithm: oidECDSA}, Sig: sig}
	si.SID.Issuer, si.SID.Serial = asn1.RawValue{FullBytes: a.leaf.RawIssuer}, a.leaf.SerialNumber
	type encap struct {
		Type    asn1.ObjectIdentifier
		Content []byte `asn1:"explicit,tag:0"`
	}
	sd, err := asn1.Marshal(struct {
		Version int
		Algs    []pkix.AlgorithmIdentifier `asn1:"set"`
		Encap   encap
		Certs   asn1.RawValue
		Signers []signer `asn1:"set"`
	}{3, []pkix.AlgorithmIdentifier{alg}, encap{oidTST, info},
		asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: a.leaf.Raw}, []signer{si}})
	if err != nil {
		return nil, err
	}
	return asn1.Marshal(struct {
		Type    asn1.ObjectIdentifier
		Content asn1.RawValue
	}{oidData, asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 0, IsCompound: true, Bytes: sd}})
}

// ServeHTTP answers timestamp requests.
func (a *Authority) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var req struct {
		Version int
		Imprint imprint
		Nonce   *big.Int `asn1:"optional"`
		CertReq bool     `asn1:"optional"`
	}
	if _, err := asn1.Unmarshal(body, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	now := time.Now
	if a.Now != nil {
		now = a.Now
	}
	token, err := a.Token(req.Imprint.Hash, now(), req.Nonce)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out, _ := asn1.Marshal(struct {
		Status struct{ Status int }
		Token  asn1.RawValue
	}{Token: asn1.RawValue{FullBytes: token}})
	w.Header().Set("Content-Type", "application/timestamp-reply")
	_, _ = w.Write(out)
}
