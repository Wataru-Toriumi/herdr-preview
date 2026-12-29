# 開発とリリース

[README](../README.md) · [使い方とキー操作](usage.md)

## ローカルでビルドする

macOS または Linux で Go 1.26 以降を使います。リポジトリのルートで次のコマンドを実行すると、Herdr にリンクする前にサンプルを開いて操作を試せます。

```sh
go build -o herdr-preview .
./herdr-preview testdata
```

引数には任意のフォルダを指定できます。たとえば `./herdr-preview docs` で起動し、[mermaid.md](mermaid.md) を選んで `Enter`、`w` の順に押すと、別ウィンドウに図が表示されます。

## Herdr にリンクする

旧 ID `herdr-preview` でリンク済みの場合は、再登録の前に次の操作が必要です。

1. Herdr を起動した状態で `herdr plugin unlink herdr-preview` を実行します。
2. キーバインドなどに指定したアクション ID を `toripeeeeee.herdr-preview.open` に変更します。

リポジトリのルートで次のコマンドを実行します。

```sh
herdr plugin link "$PWD"
```

## テスト

```sh
go test ./...
# Chrome または Chromium を使った描画テストを含める場合
HERDR_PREVIEW_TEST_CHROME=1 go test ./...
# GUI 環境で実際にプレビューウィンドウを開く場合
HERDR_PREVIEW_TEST_WINDOW=1 go test -run TestChromeWindow -count=1 ./...
```

PR と `main` への push では、[CI](../.github/workflows/ci.yml) が Linux と macOS でビルド、`go vet`、レース検出付きテストを実行します。さらに、Linux では `go mod tidy -diff` で依存関係を確認し、macOS ではヘッドレス Chrome で描画をテストします。

## リリース

### 公開前の確認

1. [`herdr-plugin.toml`](../herdr-plugin.toml) の `version` に公開するバージョンを指定します。たとえば `version = "0.1.1"` なら、`go run ./scripts/check-release v0.1.1` でタグ名と照合できます。
2. 変更を `main` にマージしたら、GitHub の **Actions → Release → Run workflow** で `main` を選びます。予定しているタグ名を入力して実行します。手動実行ではバージョン照合と CI だけを行い、タグの作成やリリースの公開は行いません。
3. 検証が通ったら `git fetch origin main --tags` を実行し、`git rev-parse origin/main` の出力が検証済みのコミットと一致することを確認します。

### 公開

検証時に指定したタグを作成し、そのタグだけを push します。

```sh
tag=v0.1.1  # 公開するバージョンに変更
git tag -a "$tag" -m "$tag" origin/main &&
  git push origin "refs/tags/$tag"
```

新しい `vX.Y.Z` タグを push すると、[Release](../.github/workflows/release.yml) がバージョン照合と CI を再実行します。公開直前にタグが検証済みのコミットを指していることを確認し、リリースノート付きの [GitHub Release](https://github.com/Wataru-Toriumi/herdr-preview/releases) を作成します。タグの移動や削除では公開しません。
