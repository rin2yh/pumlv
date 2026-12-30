# ADR 0008: go-rinlintでGoの書き方を機械的に確かめる

## Context（背景）

関数名を動詞から始める、テストを対象ごとにまとめるといった約束は、golangci-lintの標準ルールでは確かめられず、レビューに委ねていた。[go-rinlint](https://github.com/rin2yh/go-rinlint) はこれらを `go/analysis` のAnalyzerとして提供し、golangci-lintのモジュールプラグインとして組み込める。

## Decision（決定）

`.custom-gcl.yml` にgo-rinlintの全リンター（`funcname`・`mimicmock`・`nocomment`・`onelinetestdata`・`onetest`・`structsize`・`tabletest`・`testpair`）を並べ、`make lint-backend` は `golangci-lint custom` で作った `bin/golangci-lint-custom` を実行する。`.custom-gcl.yml` の `version` は `.golangci-lint-version` と揃える。

- コードコメントは `//go:` ディレクティブと `//nolint` だけにし、判断の理由は `docs/adr/` に残す。
- テストは `x.go` の隣の `x_test.go` に置き、関数・メソッドごとに1つのテスト関数（`TestFunc`・`Test_func`・`TestType_Method`）へまとめる。場合分けはサブテストかテーブルで書く。ベンチマークも同じファイルに置く。
- 処理をする関数は動詞から始め、値を返す関数は `Get` を付けない。組み込みの一覧にない動詞（`broadcast`・`debounce`・`loop`・`register`・`retry`・`unsubscribe`）は `.golangci.yml` の `verbs` に足す。

## Consequences（影響）

これらの約束はCIで確かめられ、レビューで指摘する必要がなくなる。lintの前にカスタムバイナリのビルドが必要になり、初回は1分ほどかかる。go-rinlintが求めるGoのバージョンが `go.mod` より新しいため、ビルドは `GOTOOLCHAIN=auto` で行う。コメントに書いていた理由はADR 0001・0002・0004・0007に移した。ADRの番号は判断した時期の順に振り直した。
