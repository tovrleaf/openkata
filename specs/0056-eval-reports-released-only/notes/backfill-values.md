# The hashes of the 33 reports

## What ran

For each report under `skills/*/evals/results/` on `main` at 95e44de,
`git log --diff-filter=A` found the commit that added it. `git archive`
put the skill at that commit in the scratchpad. A scratch
program computed `measurements.ShippedHash(measurements.Shipped(dir,
""))` and `measurements.EvalContentHash(dir)` on it. It compared the
shipped hash with `measurements.SecurityFor` of the report's
`skill_version`, read from the skill folder on `main`.

## Why the values are here

A builder VM gets the files at HEAD and no git history (`FilesAt` in
`internal/factory/apply.go`). A task cannot rebuild these hashes. So the
values are computed here, and written as they are.

## The values

Each report has an entry. It gives the path, the commit that added
it, and whether the shipped hash matches the version's security file.
Then come the `shipped_sha256` to add, and the `content_sha256` the
report must hold afterwards. A report that has `content_sha256` keeps it, and the value here
is that one. For the 17 reports without it, the value is
`EvalContentHash` at the commit.

```text
skills/clear-writing/evals/results/claude-sonnet-5-5/2026-12-06T083439.json
  commit 80582ae, version 1.0.0, matches release: yes
  shipped_sha256 702715789b23430b37bd0da0a50b2620da90662449fc5cd0211eb5765fd5f1b0
  content_sha256 dcc3b9b331c4fb19f91d2e942617c55fcff62f72162be658552387b6f37ff6ab
skills/clear-writing/evals/results/claude-sonnet-5-6/2026-12-28T212223.json
  commit 8b77ce2, version 1.0.0, matches release: yes
  shipped_sha256 702715789b23430b37bd0da0a50b2620da90662449fc5cd0211eb5765fd5f1b0
  content_sha256 dcc3b9b331c4fb19f91d2e942617c55fcff62f72162be658552387b6f37ff6ab
skills/commit-conventions/evals/results/claude-sonnet-5-5/2026-12-06T083525.json
  commit 80582ae, version 1.4.0, matches release: yes
  shipped_sha256 bf1895486bba3b3bc6f12b5ed0c5b0863845955a3a34e9dfda4e49eadcb11275
  content_sha256 f2e73e250a553b823ee8bb3317859c85364f4d3159aa9bc17d65a981beaad3fc
skills/commit-conventions/evals/results/claude-sonnet-5-6/2026-12-28T212724.json
  commit 8b77ce2, version 1.4.0, matches release: yes
  shipped_sha256 bf1895486bba3b3bc6f12b5ed0c5b0863845955a3a34e9dfda4e49eadcb11275
  content_sha256 f2e73e250a553b823ee8bb3317859c85364f4d3159aa9bc17d65a981beaad3fc
skills/create-adr/evals/results/claude-sonnet-5-5/2026-12-06T083721.json
  commit 80582ae, version 1.2.1, matches release: yes
  shipped_sha256 974368933e763cfd60697b57cc1f147fef83abb7e984984c33bbdf3583d4ce18
  content_sha256 5699a66efb5e57f8aeb4155a7f7090aeea47496f537510f0c23d14e6280154c4
skills/create-adr/evals/results/claude-sonnet-5-6/2026-12-28T213103.json
  commit 8b77ce2, version 1.2.1, matches release: yes
  shipped_sha256 974368933e763cfd60697b57cc1f147fef83abb7e984984c33bbdf3583d4ce18
  content_sha256 c7002e1c24eb8464eed056401fe49d3adc1269cd63c1c2a2065aa5ac28dea979
skills/create-evals/evals/results/claude-sonnet-5-5/2026-12-06T084021.json
  commit 80582ae, version 1.0.0, matches release: no
  shipped_sha256 719faf6f777a1fb1a3c80bb19f8bf75d6e9a4c6ba256ad0840e83a21efe20068
  content_sha256 01c528e9844f0d140c053ad73a6655b6e94303c9ca9d8b3e345e2535b71f6720
skills/create-evals/evals/results/claude-sonnet-5-6/2026-12-28T222213.json
  commit 9319edd, version 1.0.0, matches release: yes
  shipped_sha256 b106843811f173d13adbef3afcbca90a171b04378c5c3009ea15319bdbad4838
  content_sha256 05849941c2640fd067f358477d647f82decc28e1d51acce9b7704151be4493ca
skills/create-profile/evals/results/claude-sonnet-5-5/2026-12-06T084050.json
  commit 80582ae, version 1.1.0, matches release: yes
  shipped_sha256 2c0b3c18994c2f05861de83f37cf825c181158b911257f3ee78c1de784848493
  content_sha256 8770059cce95d5c8a0cae88ee9c14fc43eda91ccd7d888c9c54a9d8e1da51447
skills/create-profile/evals/results/claude-sonnet-5-6/2026-12-28T213138.json
  commit 8b77ce2, version 1.1.0, matches release: yes
  shipped_sha256 2c0b3c18994c2f05861de83f37cf825c181158b911257f3ee78c1de784848493
  content_sha256 48e7d0656da472fd3a108287694d5ad1b492b61dad4cb168c1707a252352f524
skills/create-rule/evals/results/claude-sonnet-5-5/2026-12-06T084137.json
  commit 80582ae, version 1.2.1, matches release: yes
  shipped_sha256 20573b4938a7eb7e6f7774e87d72931e6698020c0e9cd127c2eac491d3329a21
  content_sha256 0c471982a908227805e6020452c35a6b0728f3183418df56a6accab813d0bfd4
skills/create-rule/evals/results/claude-sonnet-5-6/2026-12-28T213301.json
  commit 8b77ce2, version 1.2.1, matches release: yes
  shipped_sha256 20573b4938a7eb7e6f7774e87d72931e6698020c0e9cd127c2eac491d3329a21
  content_sha256 0c471982a908227805e6020452c35a6b0728f3183418df56a6accab813d0bfd4
skills/create-skill/evals/results/claude-sonnet-5-5/2026-12-06T084222.json
  commit 80582ae, version 1.3.1, matches release: yes
  shipped_sha256 c12b249bcae0504d0760482b978158d2f7f9e84d61a94ec428f8c5eedbfe7c0a
  content_sha256 696ac736fbe393a9c26d0d8f125a3cc2bbab6df271110aab0e9eb1485f292370
skills/create-skill/evals/results/claude-sonnet-5-6/2026-12-28T213722.json
  commit 8b77ce2, version 1.3.1, matches release: yes
  shipped_sha256 c12b249bcae0504d0760482b978158d2f7f9e84d61a94ec428f8c5eedbfe7c0a
  content_sha256 696ac736fbe393a9c26d0d8f125a3cc2bbab6df271110aab0e9eb1485f292370
skills/critical-thinking/evals/results/claude-sonnet-4.6/2026-06-22T075103.json
  commit 34933a0, version 1.0.0, matches release: no
  shipped_sha256 7328178f61e709e1fdf785bf412ae4455fd0ef2e748e759b301a7e43d86b5f53
  content_sha256 f86d51598208528921afa6e57eb5597e76b120b88f22716cc2dc22d0bf7a3341
skills/critical-thinking/evals/results/claude-sonnet-5-5/2026-12-06T084303.json
  commit 80582ae, version 1.0.0, matches release: no
  shipped_sha256 7328178f61e709e1fdf785bf412ae4455fd0ef2e748e759b301a7e43d86b5f53
  content_sha256 4b2d9941b46915c030142493720fef2c268b3200be7eca40f6dc06e936517a87
skills/critical-thinking/evals/results/claude-sonnet-5-6/2026-12-29T154555.json
  commit 8955764, version 1.1.0, matches release: yes
  shipped_sha256 e6bff0c35fe16f69e024e0a181dd30b74bf51b54e0cf3af0a1196743f8223983
  content_sha256 3ad8c4a8d134ffd6fc39202c205fc6fc6a52eb88980bbcbc868fbe6fddb7ab5b
skills/git-worktree/evals/results/claude-sonnet-5-5/2026-12-06T084326.json
  commit 80582ae, version 1.0.1, matches release: yes
  shipped_sha256 af3cdabd538e011ead5588b64d621a278a5a10401ff3e257314e722ee07406ec
  content_sha256 f339a3ecf79dac527ae1d418a73ce88a5e298d6e5115b087538c400827046f20
skills/git-worktree/evals/results/claude-sonnet-5-6/2026-12-28T213825.json
  commit 8b77ce2, version 1.0.1, matches release: yes
  shipped_sha256 af3cdabd538e011ead5588b64d621a278a5a10401ff3e257314e722ee07406ec
  content_sha256 f339a3ecf79dac527ae1d418a73ce88a5e298d6e5115b087538c400827046f20
skills/github-create-pr/evals/results/claude-sonnet-5-5/2026-12-06T084422.json
  commit 80582ae, version 1.1.0, matches release: yes
  shipped_sha256 8cdc76d3e40effb216a30617b62b6a9dae590a8de1b944d2d7ffa9d546f07a2c
  content_sha256 6ca7eff6747f8dee599dd8b67addc877c62f4d05055e3d5ad554531968029b9b
skills/github-create-pr/evals/results/claude-sonnet-5-5/2026-12-18T103543.json
  commit e480d68, version 1.1.1, matches release: yes
  shipped_sha256 26d0270fe9d410204304af5c02e4c32a0b1359e22396f473c6a512651c2826cc
  content_sha256 ee8b21551aa4a8d132a9abb5e40ff483d75e6413f580ca39aff83d4d84df9a6c
skills/github-create-pr/evals/results/claude-sonnet-5-6/2026-12-28T214042.json
  commit 8b77ce2, version 1.1.1, matches release: yes
  shipped_sha256 26d0270fe9d410204304af5c02e4c32a0b1359e22396f473c6a512651c2826cc
  content_sha256 ee8b21551aa4a8d132a9abb5e40ff483d75e6413f580ca39aff83d4d84df9a6c
skills/grill-me/evals/results/claude-sonnet-5-5/2026-12-06T084551.json
  commit 80582ae, version 1.0.1, matches release: yes
  shipped_sha256 d7e69b736eb3065058055401d069e028999fbdd5d6d3658970bb90bb6b0158fd
  content_sha256 1c0896f341148f63cec130c015ec11c829eb5cf8c8c937d20c47b5e8ae6353df
skills/grill-me/evals/results/claude-sonnet-5-6/2026-12-28T214306.json
  commit 8b77ce2, version 1.0.1, matches release: yes
  shipped_sha256 d7e69b736eb3065058055401d069e028999fbdd5d6d3658970bb90bb6b0158fd
  content_sha256 1c0896f341148f63cec130c015ec11c829eb5cf8c8c937d20c47b5e8ae6353df
skills/grill-with-docs/evals/results/claude-sonnet-5-5/2026-12-06T084725.json
  commit 80582ae, version 1.0.0, matches release: yes
  shipped_sha256 c5e6ebd3897185c1e9e2cdec3368ea47144be1aabc0d3258df33d74fbf39343e
  content_sha256 806a589cc4a94264816f9b91fd17ee1806d0fa84f38926b23f21818bde356fe6
skills/grill-with-docs/evals/results/claude-sonnet-5-6/2026-12-28T214516.json
  commit 8b77ce2, version 1.0.0, matches release: yes
  shipped_sha256 c5e6ebd3897185c1e9e2cdec3368ea47144be1aabc0d3258df33d74fbf39343e
  content_sha256 806a589cc4a94264816f9b91fd17ee1806d0fa84f38926b23f21818bde356fe6
skills/makefile-conventions/evals/results/claude-sonnet-5-5/2026-12-06T084754.json
  commit 80582ae, version 1.0.1, matches release: yes
  shipped_sha256 bcb6384d2a6ed99f6999b9c3fe1fb5cc222f875c2590c64927e662faf0cb93fe
  content_sha256 317fa9deb6f46e347faae1592c70c1d2549c175a5b9fa7e3391b4214d7c6c2bb
skills/makefile-conventions/evals/results/claude-sonnet-5-6/2026-12-28T214606.json
  commit 8b77ce2, version 1.0.1, matches release: yes
  shipped_sha256 bcb6384d2a6ed99f6999b9c3fe1fb5cc222f875c2590c64927e662faf0cb93fe
  content_sha256 317fa9deb6f46e347faae1592c70c1d2549c175a5b9fa7e3391b4214d7c6c2bb
skills/spec-workflow/evals/results/claude-sonnet-5-5/2026-12-06T084929.json
  commit 80582ae, version 1.2.1, matches release: no
  shipped_sha256 3c0c67ba1e7d5b108364d3c1cc6548b789e100c2ce57fc3896e9fece2f4c153d
  content_sha256 e94d002ba4594b739833a5a6071828218949d18ef35c1b31e01d2ceb4fb8488d
skills/spec-workflow/evals/results/claude-sonnet-5-5/2026-12-07T230148.json
  commit 6816d1a, version 1.3.0, matches release: yes
  shipped_sha256 fecbc6c95eef7a646daf545f4e0ae90334a9cb5611ee92a773450b74b6227187
  content_sha256 1cb45e1f13a806efc55287f14556404b8447c08f718e699ec9b0a123377f0992
skills/spec-workflow/evals/results/claude-sonnet-5-6/2026-12-28T214933.json
  commit 8b77ce2, version 1.3.0, matches release: yes
  shipped_sha256 fecbc6c95eef7a646daf545f4e0ae90334a9cb5611ee92a773450b74b6227187
  content_sha256 1cb45e1f13a806efc55287f14556404b8447c08f718e699ec9b0a123377f0992
skills/web-performance-audit/evals/results/claude-sonnet-5-5/2026-12-08T114434.json
  commit 550119e, version 1.0.0, matches release: yes
  shipped_sha256 179a45a572f9cf8a1ebdb039cb597ad319de640c3be40dfca66569e8b58d4817
  content_sha256 2cf6243a2d2a1f1fe95052e82b1ebd36dee47ed6064da4499473661917661435
skills/web-performance-audit/evals/results/claude-sonnet-5-6/2026-12-28T215150.json
  commit 8b77ce2, version 1.0.0, matches release: yes
  shipped_sha256 179a45a572f9cf8a1ebdb039cb597ad319de640c3be40dfca66569e8b58d4817
  content_sha256 2cf6243a2d2a1f1fe95052e82b1ebd36dee47ed6064da4499473661917661435
```

## What it means for the plan

29 reports match their version's release. The four that do not are the
ones in `old-reports.md`. They are `create-evals` 1.0.0 (Sonnet 5.5),
`critical-thinking` 1.0.0 (Sonnet 4.6 and 5.5) and `spec-workflow`
1.2.1. After the backfill, the only score the site shows today that
goes away is `create-evals`' Sonnet 5.5.

Not proved: that each report ran on the files committed with it, as
`old-reports.md` says.
