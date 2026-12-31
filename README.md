# go-boilerplate

GoのHTTPサーバーとMySQLを使ったプロジェクトの雛形です。

## 新規プロジェクトの作成

このリポジトリのルートで次のコマンドを実行します。Go、Git、Python 3、Makeを使用します。

```sh
python3 .agents/skills/go-new-project/scripts/create.py ../my-api github.com/bayamasa/my-api
cd ../my-api
make check
```

現在のコミットから、Git履歴、作成用スキル、ECR公開設定を除いてコピーします。
出力先には既存の .git だけを残せます。MySQLのサンプル設定はローカル開発専用です。

Codexでは [.agents/skills/go-new-project](.agents/skills/go-new-project) を
`~/.codex/skills/go-new-project` にリンクすると、別の作業場所でも
`$go-new-project` を呼び出せます。

## チェック

`make check` は整形、go vet、shadow、ビルド、テストの順に実行します。
CIも同じコマンドを使います。shadowのバージョンはgo.modで管理します。
DependabotはGoモジュール、Docker、GitHub Actionsを毎週確認します。
