# DESIGN.md — plugin-user: the verb `user`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the `user` check verb, which this repository serves. Its rules have ids of their own, `D-USER-<n>`.

**D-USER-1 The `user` check verb observes whether an account exists where the check runs, and what it is.**
Its `name`, and every group it lists, names each as the system calls it. `present` is `true` unless the check
writes `false`; the check passes when the account exists and everything else it names holds, or, with
`present: false`, when there is no such account.

**D-USER-2 With `present: true` a check may name the account's `uid` and `gid`, the `group` and `not_group`
it must and must not be in, its `home`, its `shell`, and `linger` (whether its services run without anybody
logged in).** The number of an account or a group is 0 or more. With `present: false` these fields are
refused, for an account that must not exist has nothing to compare.

**D-USER-3 The verb asks the account database that programs where the check runs use, so an account of a
directory service counts too; it needs a shell, `getent` and `id` there.** When it cannot ask, the check ends
with an error; that never counts as no such account.

## Shapes

`schema/user.cue` holds `#UserCheck`: the name and `#PresenceFields`, the fields that `present: true` allows.
