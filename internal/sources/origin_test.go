package sources

import (
	"context"
	"errors"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/facts"
	"go.asvdev.tech/herdr-tq/internal/xexec"
)

func TestPRDiscoveryMixedOrigins(t *testing.T) {
	gh := fakeGitHub(t, map[string]string{
		"repos/o/svc/pulls?state=all&head=o%3Aremote":     `[{"number":2}]`,
		"repos/o/svc/pulls/1":                             `{"state":"closed","head":{"sha":"abc"}}`,
		"repos/o/svc/pulls/2":                             `{"state":"closed","head":{"sha":"abc"}}`,
		"repos/o/svc/commits/abc/check-runs?per_page=100": `{}`,
	})
	gl := fakeGitLab(t, map[string]string{
		"projects/o%2Fsvc/merge_requests?state=all&source_branch=remote": `[{"iid":2}]`,
		"projects/o%2Fsvc/merge_requests/1":                              `{"state":"closed"}`,
		"projects/o%2Fsvc/merge_requests/2":                              `{"state":"closed"}`,
	})
	gh.Remote, gl.Remote = originURL, originURL
	for _, tc := range []struct {
		host, link string
		find       func(context.Context, facts.WatchTarget) ([]facts.PRFact, error)
	}{
		{gh.Host, "https://github.com/o/svc/pull/1", GitHubPRs{gh}.Find},
		{gl.Host, "https://gitlab.example.com/o/svc/-/merge_requests/1", gl.Find},
	} {
		t.Run(tc.host, func(t *testing.T) {
			ctx := t.Context()
			local, published := t.TempDir(), t.TempDir()
			for _, dir := range []string{local, published} {
				if _, err := xexec.Git(ctx, dir, "init", "-q"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := xexec.Git(ctx, published, "remote", "add", "origin", "https://"+tc.host+"/o/svc.git"); err != nil {
				t.Fatal(err)
			}
			target := facts.WatchTarget{Subs: []facts.WatchSub{
				{Suffix: "a", Branch: "local", Clone: local, PRs: []facts.PR{{URL: tc.link}}},
				{Suffix: "b", Branch: "remote", Clone: published},
			}}
			got, err := tc.find(ctx, target)
			if err != nil || len(got) != 2 || got[0].Sub != "a" || got[0].Number != 1 || got[1].Sub != "b" || got[1].Number != 2 {
				t.Fatalf("expected linked and discovered PRs: %+v %v", got, err)
			}
			target.Subs[0].Clone = t.TempDir()
			got, err = tc.find(ctx, target)
			var gitErr *xexec.Error
			if !errors.As(err, &gitErr) || len(got) != 2 {
				t.Fatalf("expected Git error alongside PRs: %+v %v", got, err)
			}
		})
	}
}
