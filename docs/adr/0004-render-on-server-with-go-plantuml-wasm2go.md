# ADR 0004: 描画をサーバー側のgo-plantuml-wasm2goで行う

## Context（背景）

これまではブラウザで公式の`plantuml.js`（TeaVM版）と`viz-global.js`を動かして描画していた。この方式では、ローカルファイルの`!include`と標準ライブラリが使えず、大きな図は遅かった（699行のER図で約3秒）。PlantUML本体をJavaからGoに変換した[go-plantuml-wasm2go](https://github.com/rin2yh/go-plantuml-wasm2go)が、MIT版の全機能をcgoなしで提供するようになった。

## Decision（決定）

描画をサーバー側に移し、`/api/render`がgo-plantuml-wasm2goで作ったSVGを返す。ブラウザ側のエンジンと、それを同梱するスクリプトは削除する。

- 図ごとに新しいエンジンを動かす。同時に描く数はCPU数までとし、順番を待つ間にキャンセルされたリクエストは描かない。
- 図が`!include`で読める範囲は、その図の監視元（`FileEntry.Source`）のフォルダー以下とする。フォルダーを渡した場合はそのフォルダー、ファイルを1つ渡した場合はそのファイルのフォルダーになる。相対パスは図のあるフォルダーを基準にする。範囲の外は、go-plantuml-wasm2goが`..`やシンボリックリンクを含めて拒否する。
- `/api/render`は`/api/file`と同じく、Registryにあるファイルだけを受け付ける。
- 再読み込み中は、新しい図ができるまで前の図を表示したままにする。

## Consequences（影響）

- `!include`、標準ライブラリ、テーマが使える。699行のER図は約0.25秒で描ける。
- バイナリが大きくなる。linux/amd64で13.6MBから約68MB、配布物（gzip）は約5MBから約29MBになる。
- 描画1回ごとに、サーバーのメモリを約90〜130MB使う。描画が終われば解放される。
- クラス図などの配置が、GraphvizからPlantUML内蔵のSmetanaに変わり、見た目が変わる図がある。
- URLの`!include`は使えない。非常に大きな図（5,000メッセージのシーケンス図など）は、エンジンのメモリ不足でエラーになる。
- `!include`で読んだファイルは監視の対象外で、保存しても図は自動では更新されない。`--ext`の対象のファイルが監視フォルダーにあれば、ツリーの更新は起きる。
- ライセンス表記は、`credits/go.txt`に含まれるgo-plantuml-wasm2goのNOTICEで賄う。手書きの`credits/vendored.txt`は不要になった。エンジンは公式のMIT版と同じく、GPLのテーマ`sunlust`などをデータとして含む。
