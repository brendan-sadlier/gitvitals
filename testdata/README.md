Fixture repositories (`clean-repository`, `problematic-repository`, `missing-docs`)
are built at test time by `internal/testutil.Fixture`, because nested `.git`
directories can't be committed.