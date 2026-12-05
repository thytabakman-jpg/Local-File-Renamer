package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T) (Manifest, ed25519.PublicKey, ed25519.PrivateKey, []byte) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil { t.Fatal(err) }
	payload := []byte("disposable installer fixture")
	h := sha256.Sum256(payload)
	return Manifest{"4.15",strings.Repeat("a",40),InstallerName,hex.EncodeToString(h[:]),int64(len(payload))},pub,priv,payload
}

func signed(t *testing.T, m Manifest, private ed25519.PrivateKey) ([]byte, []byte) {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil { t.Fatal(err) }
	return b, ed25519.Sign(private,b)
}

func TestVerifiedStage(t *testing.T) {
	m,pub,priv,payload := fixture(t)
	raw,sig := signed(t,m,priv)
	c,err := VerifyManifest(raw,sig,pub,"4.14")
	if err != nil { t.Fatal(err) }
	dir := t.TempDir()
	path,err := Stage(dir,c,bytes.NewReader(payload))
	if err != nil { t.Fatal(err) }
	b,err := os.ReadFile(path)
	if err != nil || !bytes.Equal(b,payload) { t.Fatal("staged bytes differ",err) }
	if c.Manifest() != m { t.Fatal("manifest differs") }
}

func TestManifestRejectsUnsafeCandidates(t *testing.T) {
	m,pub,priv,_ := fixture(t)
	for _,tc := range []struct{name string; change func(*Manifest)}{
		{"same",func(m *Manifest){m.Version="4.14"}},
		{"downgrade",func(m *Manifest){m.Version="4.9"}},
		{"prerelease",func(m *Manifest){m.Version="4.15-rc"}},
		{"leading zero",func(m *Manifest){m.Version="4.015"}},
		{"wrong installer",func(m *Manifest){m.Installer="../other.exe"}},
		{"invalid hash",func(m *Manifest){m.SHA256=strings.Repeat("z",64)}},
		{"missing source",func(m *Manifest){m.SourceCommit=""}},
		{"zero size",func(m *Manifest){m.Size=0}},
		{"oversize",func(m *Manifest){m.Size=MaxInstallerBytes+1}},
	} {t.Run(tc.name,func(t *testing.T){
		bad := m; tc.change(&bad)
		raw,sig := signed(t,bad,priv)
		if _,err := VerifyManifest(raw,sig,pub,"4.14"); err == nil {t.Fatal("unsafe candidate accepted")}
	})}
	raw,sig := signed(t,m,priv)
	raw[0] ^= 1
	if _,err := VerifyManifest(raw,sig,pub,"4.14"); err == nil {t.Fatal("tampered manifest accepted")}
	raw,sig = signed(t,m,priv)
	other,_,err := ed25519.GenerateKey(nil)
	if err != nil {t.Fatal(err)}
	if _,err := VerifyManifest(raw,sig,other,"4.14"); err == nil {t.Fatal("wrong signer accepted")}
	if _,err := VerifyManifest(raw,sig,nil,"4.14"); err == nil {t.Fatal("absent key accepted")}
}

func TestStageRejectsInvalidBytes(t *testing.T) {
	m,pub,priv,payload := fixture(t)
	raw,sig := signed(t,m,priv)
	c,err := VerifyManifest(raw,sig,pub,"4.14")
	if err != nil {t.Fatal(err)}
	tampered := append([]byte(nil),payload...); tampered[0] ^= 1
	for _,b := range [][]byte{payload[:len(payload)-1],append(append([]byte(nil),payload...),0),tampered} {
		dir := t.TempDir()
		if path,err := Stage(dir,c,bytes.NewReader(b)); err == nil || path != "" {t.Fatal("invalid installer accepted")}
		entries,err := os.ReadDir(dir)
		if err != nil || len(entries)!=0 {t.Fatal("rejected stage left files",err)}
	}
	if _,err := Stage(t.TempDir(),Candidate{},bytes.NewReader(payload)); err == nil {t.Fatal("unverified candidate accepted")}
}

func TestVersionOrdering(t *testing.T) {
	for _,tc := range []struct{target,current string; want bool}{
		{"4.10","4.9",true},{"5.0","4.99",true},{"4.14.1","4.14",true},{"4.14.0","4.14",false},
	} {got,err := newer(tc.target,tc.current); if err != nil || got != tc.want {t.Fatal(tc,got,err)}}
}
