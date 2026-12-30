package user

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	pb "github.com/opencharly/spec/proto"
)

type check = map[string]any

// programs puts shell scripts in front of the venue's own programs.
func programs(t *testing.T, scripts map[string]string) {
	t.Helper()
	bin := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
}

func ask(t *testing.T, plugin pb.CharlyClient, name string, with check) (said string, passed bool, failed string) {
	t.Helper()
	input := check{"name": name, "present": true}
	for k, v := range with {
		input[k] = v
	}
	seen, failed := plugintest.Check(t.Context(), t, plugin, "user", input, check{"run_as": "daemon"})
	return seen.Stdout + seen.Stderr, seen.ExitStatus == 0, failed
}

func TestThePluginSeesTheAccountsOfTheVenue(t *testing.T) {
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	for _, c := range []struct {
		name string
		with check
		want string // "" passes, and any other text is what the failed check says
	}{
		{"root", check{"uid": 0, "gid": 0, "home": "/root", "group": []string{"root"}, "not_group": []string{"nobody"}, "linger": false}, ""},
		{"root", check{"present": false}, "the user root has uid 0"},
		{"root", check{"uid": 1}, "uid: expected 1"},
		{"nobody", check{"uid": 1}, "uid: expected 1"},
		{"nobody", check{"uid": 0}, "uid: expected 0"},
		{"nobody", check{"gid": 0}, "gid: expected 0"},
		{"0", check{}, "there is no user 0"}, // it is root's number
		{"--help", check{"present": false}, ""},
		{"nobody", check{"linger": false}, ""}, // it has no session
		{"nobody", check{"linger": true}, "linger: expected true"},
		{"charly-absent", check{}, "there is no user charly-absent"},
		{"charly-absent", check{"present": false}, ""},
		{"charly-absent; getent passwd root; id -nG; echo true; exit", check{"present": false}, ""}, // a name is never a command
	} {
		said, passed, failed := ask(t, plugin, c.name, c.with)
		if failed != "" || passed != (c.want == "") || !strings.Contains(said, c.want) {
			t.Errorf("%s %v: %q, error %q; want %q", c.name, c.with, said, failed, c.want)
		}
		if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" || asked[0].Identity != "" {
			t.Errorf("the venue was asked for %+v, want one command as daemon in the check's own venue", asked)
		}
	}
	// A check that omits `present` expects the account to exist: the schema's default is true.
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "user", check{"name": "nobody"}, nil); failed != "" || seen.ExitStatus != 0 || !strings.Contains(seen.Stdout+seen.Stderr, "the user nobody has uid") {
		t.Errorf("present omitted: observed %+v, error %q", seen, failed)
	}
}

func TestEachValueOfAnAccountIsCompared(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	is, err := read("app:x:200:300:An app, with a comment:/srv/app:/bin/false\napp\x00domain users\x00true\n")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(is), "{200 300 /srv/app /bin/false true [app domain users]}"; got != want {
		t.Errorf("read %s, want %s", got, want)
	}
	programs(t, map[string]string{"getent": "echo 'app:x:200:300::/srv/app:/bin/false'", "id": `printf 'app\0web\0domain users\0'`})
	for _, c := range []struct {
		with check
		want string
	}{
		{check{"uid": 200, "gid": 300, "home": "/srv/app", "shell": "/bin/false", "group": []string{"web", "app", "domain users"}}, ""},
		{check{"gid": 200}, "gid: expected 200"},
		{check{"home": "/srv"}, "home: expected /srv"},
		{check{"shell": "/bin/sh"}, "shell: expected /bin/sh"},
		{check{"group": []string{"web", "we"}}, "group: expected we"},
		{check{"group": []string{"domain"}}, "group: expected domain"},
		{check{"not_group": []string{"we", "web"}}, "not_group: web is one of them"},
	} {
		said, passed, failed := ask(t, plugin, "app", c.with)
		if failed != "" || passed != (c.want == "") || !strings.Contains(said, c.want) {
			t.Errorf("%v: %q, error %q; want %q", c.with, said, failed, c.want)
		}
	}
}

func TestThePluginAnswersAnErrorWhenNothingWasSeen(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	for _, output := range []string{"", "app:x:200:300::/srv/app\napp\x00true\n", "app:x:200:300::/srv/app:/bin/false\napp\x00", "app:x:200:300::/srv/app:/bin/false\ntrue\n"} {
		if is, err := read(output); err == nil {
			t.Errorf("%q is read as %v", output, is)
		}
	}
	for field, value := range (check{"uid": 0, "gid": 0, "group": []string{"a"}, "not_group": []string{"a"}, "home": "/a", "shell": "/a", "linger": false}) {
		if said, _, failed := ask(t, plugin, "root", check{"present": false, field: value}); !strings.HasPrefix(failed, "invalid: ") {
			t.Errorf("no account, with %s: %q, error %q", field, said, failed)
		}
	}
	closed := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	if seen, failed := plugintest.Check(t.Context(), t, closed, "user", check{"name": "a", "present": false}, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: observed %+v, error %q", seen, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, closed, "port", check{"name": "a", "present": false}, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}

	programs(t, map[string]string{"getent": "exit 127"})
	if said, _, failed := ask(t, plugin, "charly-absent", check{"present": false}); !strings.HasPrefix(failed, "unavailable: charly-absent: exit status 127") {
		t.Errorf("without getent: %q, error %q", said, failed)
	}
	programs(t, map[string]string{"getent": "echo 'app:x:200:300::/srv/app:/bin/false'", "id": "exit 2"})
	if said, _, failed := ask(t, plugin, "app", check{"present": false}); !strings.HasPrefix(failed, "unavailable: app: ") {
		t.Errorf("without its groups: %q, error %q", said, failed)
	}
}

func TestAnAccountThatLingersIsSeen(t *testing.T) {
	marks, err := os.ReadDir("/var/lib/systemd/linger")
	if err != nil || len(marks) == 0 {
		t.Skip("no account of this machine lingers")
	}
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	for _, m := range marks {
		for _, lingers := range []bool{true, false} {
			said, passed, failed := ask(t, plugin, m.Name(), check{"linger": lingers})
			if failed != "" || passed != lingers {
				t.Errorf("linger %v: %q, error %q", lingers, said, failed)
			}
		}
	}
}
