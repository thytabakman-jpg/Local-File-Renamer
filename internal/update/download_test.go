package update

import (
	"context"
	"net/url"
	"testing"
)

func TestReleaseURLPolicy(t *testing.T) {
	for _, tc := range []struct{ raw string; want bool }{
		{releaseRoot+"latest/download/UPDATE-MANIFEST.json",true},
		{"https://release-assets.githubusercontent.com/example?sig=example",true},
		{"http://github.com/thytabakman-jpg/Local-File-Renamer/releases/latest",false},
		{"https://github.com/other/repo/releases/latest",false},
		{"https://github.com.evil.example/thytabakman-jpg/Local-File-Renamer/releases/latest",false},
		{"https://github.com:444/thytabakman-jpg/Local-File-Renamer/releases/latest",false},
		{"https://user@github.com/thytabakman-jpg/Local-File-Renamer/releases/latest",false},
		{"https://localhost/file",false},
		{"https://release-assets.githubusercontent.com/file#fragment",false},
	} {
		u,err:=url.Parse(tc.raw)
		if err != nil || allowedReleaseURL(u)!=tc.want {t.Fatal(tc,err)}
	}
}

func TestFetchRequiresTrustBeforeNetwork(t *testing.T) {
	if path,_,err:=FetchLatest(context.Background(),t.TempDir(),"4.14",nil); err==nil || path!="" {t.Fatal("missing trusted key accepted")}
}
