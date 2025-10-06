Go CLI greeting example
=======================

This Cram test shows the output of the greeting CLI under a few
scenarios.

  $ cd "$TESTDIR"/..

  $ go run ./cmd/greet/main.go

  $ go run ./cmd/greet Alice

  $ go run ./cmd/greet --shout "gopher friends"

  $ go run ./cmd/greet -h
