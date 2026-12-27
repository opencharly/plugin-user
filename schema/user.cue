// The `user` verb: whether an account exists, and what it is. The fields beside it, such as run_as and
// timeout, are spec's, not the verb's (D-VERB-3).
//
// params/cue_types_gen.go is generated from this file; params/params_test.go holds the two together.

package schema

import "github.com/opencharly/spec/schema"

// #UserCheck — what a check writes under `user`: the account, whether it exists, its numbers, the groups it
// must and must not be in, its home, its shell, and whether its services run without a session.
#UserCheck: {
	name!: schema.#Text
	schema.#PresenceFields...
	present: *true | bool // the one field the rule below names
	uid?:       schema.#AccountNumber @go(,optional=nillable) // 0 is root
	gid?:       schema.#AccountNumber @go(,optional=nillable)
	group?:     schema.#TextSet
	not_group?: schema.#TextSet
	home?:      schema.#AbsPath
	shell?:     schema.#AbsPath
	linger?:    bool @go(,optional=nillable) // absent: either will do
	if present == false {
		uid?:       _|_ // D-PAT-4: an account that must not exist has nothing to compare
		gid?:       _|_
		group?:     _|_
		not_group?: _|_
		home?:      _|_
		shell?:     _|_
		linger?:    _|_
	}
}
