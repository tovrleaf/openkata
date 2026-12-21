# Risk test: pushing over HTTPS while origin is SSH

Run on 2026-12-21, in a clone of `tovrleaf/kobo-app-test` whose
`origin` is `git@github.com:tovrleaf/kobo-app-test.git`.

## What ran

1. A push to `https://github.com/tovrleaf/kobo-app-test.git` with an
   `http.https://github.com/.extraheader` from `GIT_CONFIG_*`
   variables. It pushed, and a push with a bogus token pushed too
2. The same with a credential helper that reads the token from an
   environment variable, after `credential.helper=` resets the list.
   A bogus token pushed again
3. `GIT_TRACE` showed why: `~/.gitconfig` has
   `url.git@github.com:.insteadOf https://github.com/`, so git turned
   every HTTPS URL into SSH and pushed with my key. GitHub's activity
   log named `tovrleaf` as the pusher
4. A push to `https://x-access-token@github.com/tovrleaf/kobo-app-test.git`,
   which the `insteadOf` prefix does not match, with these variables:

   ```text
   GIT_TERMINAL_PROMPT=0
   GIT_CONFIG_COUNT=2
   GIT_CONFIG_KEY_0=credential.helper    GIT_CONFIG_VALUE_0=
   GIT_CONFIG_KEY_1=credential.helper
   GIT_CONFIG_VALUE_1=!f() { test "$1" = get || exit 0; echo "password=${KOBO_GH_TOKEN}"; }; f
   KOBO_GH_TOKEN=<the installation token>
   ```

## What came back

With step 4, a bogus token failed with `Authentication failed`, and
the real token pushed. GitHub's activity log named
`openkata-kobo[bot]` as the pusher. The token was not in git's output.
After the push, `git fetch origin <branch>` and `git branch -u
origin/<branch>` made the branch track `origin` again.

## What it means

**Passed** after one change: the push URL names the user,
`https://x-access-token@github.com/<owner>/<repo>.git`, so that no
`insteadOf` rule turns it into SSH. The token reaches git only through
the environment of the one `git push`: never the URL, a command line
or a file. After each push, kobo must also check that it pushed as
the app. A URL rewrite we did not foresee would push as me without an
error. Asking for the push's actor is one way. Refusing when
`git config --get-urlmatch url.insteadof` changes the URL is cheaper.
