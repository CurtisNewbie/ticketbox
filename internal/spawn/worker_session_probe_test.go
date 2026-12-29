// Seam: Spawn domain service — OpenCode session probe for Worker liveness without a tmux pty,
// against the fake OpenCode service discovered through HOME's service.json.
package spawn

import (
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func TestProbeOpenCodeSessionReportsExistenceAndStatusWithoutPty(t *testing.T) {
	rail := miso.EmptyRail()
	home := t.TempDir()
	t.Setenv("HOME", home)

	t.Run("service file unavailable", func(t *testing.T) {
		probe := ProbeOpenCodeSession(rail, "ses_probe")
		if probe != (OpenCodeSessionProbe{}) {
			t.Fatalf("probe without service file = %+v, want unknown", probe)
		}
	})

	oc := newFakeOpenCode(t)
	writeServiceFile(t, home, oc.server.URL, oc.password)

	t.Run("session missing", func(t *testing.T) {
		probe := ProbeOpenCodeSession(rail, "ses_missing")
		if probe != (OpenCodeSessionProbe{Known: true}) {
			t.Fatalf("missing session probe = %+v, want known missing", probe)
		}
	})

	t.Run("session statuses", func(t *testing.T) {
		cases := []struct {
			name    string
			session fakeOpenCodeSession
			active  []string
			forms   []string
			want    string
		}{
			{"idle", fakeOpenCodeSession{ID: "ses_probe", Directory: "/work"}, nil, nil, SessionStatusIdle},
			{"working", fakeOpenCodeSession{ID: "ses_probe", Directory: "/work"}, []string{"ses_probe"}, nil, SessionStatusWorking},
			{"waiting", fakeOpenCodeSession{ID: "ses_probe", Directory: "/work"}, []string{"ses_probe"}, []string{"ses_probe"}, SessionStatusWaiting},
			{"error", fakeOpenCodeSession{ID: "ses_probe", Directory: "/work", Outcome: sessionOutcomeFailed}, nil, nil, SessionStatusError},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				oc.set(func(f *fakeOpenCode) {
					f.sessions = []fakeOpenCodeSession{c.session}
					f.active = c.active
					f.formItems = map[string][]string{"/work": c.forms}
					f.permissionItems = map[string][]string{}
				})
				probe := ProbeOpenCodeSession(rail, "ses_probe")
				if !probe.Known || !probe.Exists || probe.Status != c.want {
					t.Fatalf("probe = %+v, want known existing status %q", probe, c.want)
				}
			})
		}
	})

	t.Run("status unavailable keeps existence known", func(t *testing.T) {
		oc.set(func(f *fakeOpenCode) {
			f.sessions = []fakeOpenCodeSession{{ID: "ses_probe", Directory: "/work"}}
			f.active = nil
			f.activeStatus = 500
		})
		probe := ProbeOpenCodeSession(rail, "ses_probe")
		if !probe.Known || !probe.Exists || probe.Status != "" {
			t.Fatalf("probe with unavailable active status = %+v, want known existing with empty status", probe)
		}
	})
}
