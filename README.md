# plugin-user

The `user` check verb: whether an account exists where the check runs, and what it is.

## What it provides

- `verb:user` — takes the `name` of an account, and `present`, which is `true` unless the check writes `false`.
  The check passes when the account exists and everything else it names holds, or, with `present: false`
  alone, when there is no such account.

| Field | What it is compared with |
|---|---|
| `uid`, `gid` | the numbers of the account and of its primary group |
| `group`, `not_group` | groups the account must be in, and groups it must not be in |
| `home`, `shell` | the home directory and the login shell |
| `linger` | whether the account's services run without anybody logged in |

The verb needs a shell, `getent` and `id` where the check runs. It asks the account database that programs there
use, so an account of a directory service counts too. When it cannot ask, the check ends with an error; it never
counts as "no such account".

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the account:

```yaml
- check: the service has an account without a login
  user: {name: app, home: /var/lib/app, shell: /usr/sbin/nologin, not_group: [wheel]}

- check: the services of the runner survive its logout
  user: {name: runner, linger: true}

- check: the account of the installer is gone
  user: {name: setup, present: false}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-user/plugin-user/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
