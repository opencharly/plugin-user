package user

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesANameAndWhatTheAccountIs(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#UserCheck": {
		`{"name":"sshd"}`:                                       true,
		`{"name":"sshd","present":false}`:                       true,
		`{"name":"sshd","present":false,"uid":0}`:               false,
		`{"name":"sshd","present":false,"gid":0}`:               false,
		`{"name":"sshd","present":false,"group":["wheel"]}`:     false,
		`{"name":"sshd","present":false,"not_group":["wheel"]}`: false,
		`{"name":"sshd","present":false,"home":"/root"}`:        false,
		`{"name":"sshd","present":false,"shell":"/bin/sh"}`:     false,
		`{"name":"sshd","present":false,"linger":true}`:         false,
		`{"name":"root","uid":0}`:                               true,
		`{"name":"sshd","gid":74,"home":"/run/sshd","shell":"/usr/sbin/nologin","not_group":["wheel"],"linger":false}`: true,
		`{"name":"sshd","group":["sshd"]}`:         true,
		`{"name":"sshd","group":"sshd"}`:           false,
		`{"name":"sshd","uid":-1}`:                 false,
		`{"name":"sshd","uid":"74"}`:               false,
		`{"name":"sshd","home":"run"}`:             false,
		`{"name":"_apt","group":["domain users"]}`: true,
		`{"name":""}`:                              false,
		`{"uid":74}`:                               false,
		`"sshd"`:                                   false,
		`{"name":"sshd","phase":"ready"}`:          false,
		`{"user":{"name":"sshd"}}`:                 false,
	}})
}
