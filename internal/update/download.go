package update

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const releaseRoot = "https://github.com/thytabakman-jpg/Local-File-Renamer/releases/"
const manifestName = "UPDATE-MANIFEST.json"
const signatureName = "UPDATE-MANIFEST.sig"

func allowedReleaseURL(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Fragment != "" { return false }
	switch u.Host {
	case "github.com":
		return strings.HasPrefix(u.Path,"/thytabakman-jpg/Local-File-Renamer/releases/")
	case "release-assets.githubusercontent.com","objects.githubusercontent.com":
		return true
	default:
		return false
	}
}

func releaseClient() *http.Client {
	return &http.Client{Timeout: 15*time.Minute, Transport: &http.Transport{ResponseHeaderTimeout: 30*time.Second},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via)>=6 || !allowedReleaseURL(req.URL) {return errors.New("release redirect rejected")}
			return nil
		}}
}

func download(ctx context.Context, client *http.Client, link string) (io.ReadCloser,error) {
	req,err := http.NewRequestWithContext(ctx,http.MethodGet,link,nil)
	if err != nil {return nil,err}
	if !allowedReleaseURL(req.URL) {return nil,errors.New("invalid release URL")}
	r,err := client.Do(req)
	if err != nil {return nil,err}
	if r.StatusCode != http.StatusOK {r.Body.Close();return nil,fmt.Errorf("release HTTP %d",r.StatusCode)}
	return r.Body,nil
}

func readAsset(ctx context.Context, client *http.Client, link string, limit int64) ([]byte,error) {
	r,err := download(ctx,client,link)
	if err != nil {return nil,err}
	defer r.Close()
	b,err := io.ReadAll(io.LimitReader(r,limit+1))
	if err != nil {return nil,err}
	if int64(len(b))>limit {return nil,errors.New("release metadata exceeds limit")}
	return b,nil
}

// FetchLatest stages a newer signed release from the authoritative repository.
// A missing signing key, unsigned release or unavailable network is a safe
// failure. No file from the network is ever executed by this package.
func FetchLatest(ctx context.Context, dir,current string,key ed25519.PublicKey) (string,Manifest,error) {
	if len(key)!=ed25519.PublicKeySize {return "",Manifest{},errors.New("trusted release key not configured")}
	client:=releaseClient()
	defer client.CloseIdleConnections()
	latest:=releaseRoot+"latest/download/"
	raw,err:=readAsset(ctx,client,latest+manifestName,4096)
	if err != nil {return "",Manifest{},err}
	sig,err:=readAsset(ctx,client,latest+signatureName,ed25519.SignatureSize)
	if err != nil {return "",Manifest{},err}
	c,err:=VerifyManifest(raw,sig,key,current)
	if err != nil {return "",Manifest{},err}
	m:=c.Manifest()
	r,err:=download(ctx,client,releaseRoot+"download/v"+m.Version+"/"+InstallerName)
	if err != nil {return "",Manifest{},err}
	defer r.Close()
	path,err:=Stage(dir,c,r)
	if err != nil {return "",Manifest{},err}
	return path,m,nil
}
