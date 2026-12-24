// Package user is the `user` check verb: it observes whether an account exists where the check runs, and what
// it is (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package user

import (
	"context"
	"embed"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/opencharly/plugin-user/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-user", module, "schema", "user", observe)
}

// probe prints the account's line of passwd(5), its groups with a NUL after each, because a name may have a
// space, and whether it lingers. The mark it reads for that is the file `loginctl enable-linger` writes, which
// is there without a running systemd.
const probe = `getent passwd -- "$name" && id -nGz -- "$name" && if [ -e "/var/lib/systemd/linger/$name" ]; then echo true; else echo false; fi`

// notFound is the exit status of getent(1) for a name that is not in the database.
const notFound = 2

func observe(ctx context.Context, check *sdk.VerbCheck, in params.UserCheck) (spec.CheckOutput, error) {
	if !in.Present && (in.Uid != nil || in.Gid != nil || len(in.Group)+len(in.Not_group) > 0 || in.Home != "" || in.Shell != "" || in.Linger != nil) {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "an account that must not exist has nothing to compare: write present: false alone")
	}
	stdout, stderr, exit, err := check.Run(ctx, "name="+shellquote.ShellQuote(string(in.Name))+"; "+probe)
	if err != nil {
		return spec.CheckOutput{}, err
	}
	// getent takes a number for the account that has it, and a check names an account.
	if exit == notFound && stdout == "" || exit == 0 && !strings.HasPrefix(stdout, string(in.Name)+":") {
		seen := fmt.Sprintf("there is no user %s", in.Name)
		if in.Present {
			return kit.Failf("%s", seen), nil
		}
		return kit.Observe(seen), nil
	}
	if exit != 0 {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: exit status %d: %s", in.Name, exit, strings.TrimSpace(stderr))
	}
	a, err := read(stdout)
	if err != nil {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", in.Name, err)
	}
	seen := fmt.Sprintf("the user %s has uid %s, gid %s, home %s, shell %s and the groups %s; it lingers: %s",
		in.Name, a.uid, a.gid, a.home, a.shell, strings.Join(a.group, ", "), a.linger)
	if !in.Present {
		return kit.Failf("%s", seen), nil
	}
	if unmet := a.unmet(in); len(unmet) > 0 {
		return kit.Failf("%s: %s", seen, strings.Join(unmet, "; ")), nil
	}
	return kit.Observe(seen), nil
}

type account struct {
	uid, gid, home, shell, linger string
	group                         []string
}

// read reads what probe prints. The first line is `<name>:<password>:<uid>:<gid>:<comment>:<home>:<shell>`.
func read(output string) (account, error) {
	line, rest, _ := strings.Cut(output, "\n")
	fields, group := strings.Split(line, ":"), strings.Split(rest, "\x00")
	linger, whole := strings.CutSuffix(group[len(group)-1], "\n")
	if len(fields) != 7 || len(group) < 2 || !whole {
		return account{}, fmt.Errorf("the account is printed as %q", output)
	}
	return account{uid: fields[2], gid: fields[3], home: fields[5], shell: fields[6], group: group[:len(group)-1], linger: linger}, nil
}

// unmet says which expectations about the account do not hold.
func (a account) unmet(in params.UserCheck) []string {
	var unmet []string
	compare := func(name, seen, want string) {
		if seen != want {
			unmet = append(unmet, fmt.Sprintf("%s: expected %s", name, want))
		}
	}
	if in.Uid != nil {
		compare("uid", a.uid, fmt.Sprint(*in.Uid))
	}
	if in.Gid != nil {
		compare("gid", a.gid, fmt.Sprint(*in.Gid))
	}
	if in.Home != "" {
		compare("home", a.home, string(in.Home))
	}
	if in.Shell != "" {
		compare("shell", a.shell, string(in.Shell))
	}
	if in.Linger != nil {
		compare("linger", a.linger, strconv.FormatBool(*in.Linger))
	}
	for _, g := range in.Group {
		if !slices.Contains(a.group, string(g)) {
			unmet = append(unmet, fmt.Sprintf("group: expected %s", g))
		}
	}
	for _, g := range in.Not_group {
		if slices.Contains(a.group, string(g)) {
			unmet = append(unmet, fmt.Sprintf("not_group: %s is one of them", g))
		}
	}
	return unmet
}
