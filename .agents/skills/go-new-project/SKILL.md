---
name: go-new-project
description: Goで新しいプロジェクトや独立したモジュールを作成するときに、bayamasa/go-boilerplate をコピーして初期化する。既存モジュールへの機能追加には使わない。
---

新規のGoプロジェクトは https://github.com/bayamasa/go-boilerplate を起点にする。

1. 作成先とモジュールパスを依頼や新規リポジトリの origin から決める。未指定ならディレクトリ名から github.com/bayamasa/<name> を仮定し、その旨を伝える。
2. テンプレートを一時ディレクトリに git clone --depth 1 して既定ブランチの内容を使う。ユーザー指定の版があればそちらを優先する。既定ブランチに作成スクリプトがまだない場合は、このスキルのリンク先を含む go-boilerplate のコミットを使い、使用した版を明示する。
3. クローンのルートで次を実行する。出力先は絶対パスで指定する。

   ```sh
   go run ./.agents/skills/go-new-project/scripts/create.go /path/to/my-api github.com/bayamasa/my-api
   ```

4. 既存ファイルがある場合は一時出力先で生成し、差分を確認して既存の作業を保つ。コピー先の .git と origin は維持する。
5. 用途に合わせてサンプルのHTTPサーバーやMySQL構成を調整する。コピー先で make check を実行し、元のモジュールへの参照が残っていないことを確認する。作成先、モジュールパス、テンプレートのコミットと検証結果を報告する。
