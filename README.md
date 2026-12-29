# herdr-preview

Herdr のワークスペースをフォルダツリーでたどり、選んだ Markdown や HTML を隣に表示するプラグインです。HTML は見出し、表、引用、コード、リンクなどを端末向けに描画します。表はペインの幅に合わせて折り返し、幅が足りない場合や結合セルがある場合は行ごとに表示します。

通常はテキストで表示し、画像には代替テキストを使います。ファイルを開いて `i` を押すと、ローカルの CSS や画像、Mermaid 図を含むページを同じペインで確認できます。`w` で別ウィンドウの WebView を開けます。JavaScript が必要な HTML は `b` でブラウザに送れます。

画像表示と WebView では、スタイル指定のない HTML に Markdown と共通のダークテーマを適用します。`<style>`、スタイルシートへのリンク、`style` 属性などがあるページでは、元のデザインを優先します。HTML ファイル自体は書き換えません。

## スクリーンショット

### ペイン内の画像表示（Kitty Graphics）

macOS の kitty 0.51.1 で Herdr 0.9.5 を起動し、ファイルを開いて `i` を押したときの画面です。ペインの画像は描画ライブラリの移行前に撮影したため、現在の Mermaid 図とは配置や配色が少し異なります。

**Markdown と Mermaid** · [`docs/mermaid.md`](docs/mermaid.md)

![左のツリーで mermaid.md を選択し、右のペインに Mermaid のフローチャートとキー操作の表を表示](docs/images/kitty-markdown.png)

**HTML** · [`testdata/report.html`](testdata/report.html)

![右のペインにダークテーマのリリースレポートを表示。行ごとに背景色が変わる表、引用、キー名、コードが並ぶ](docs/images/kitty-html.png)

**拡大表示** · `f` でフォルダツリーを隠し、もう一度押すと元の幅に戻ります。

![フォルダツリーを隠し、広いペインの中央に Mermaid 図と表を表示](docs/images/kitty-expanded.png)

### テキスト表示

**Markdown** · [`docs/mermaid.md`](docs/mermaid.md)

![右のペインに Markdown の見出し、Mermaid の定義文、キー操作の表、引用を色分けして表示](docs/images/herdr-markdown.png)

**HTML** · [`testdata/report.html`](testdata/report.html)

![右のペインに見出し、状態の表、引用、リンク、コードを色分けして表示](docs/images/html-pane.png)

### 別ウィンドウでの表示（WebView）

[`docs/mermaid.md`](docs/mermaid.md)（Chrome のアプリモードでの描画例）

![Markdown のフローチャートとキー操作の表を別ウィンドウに表示](docs/images/webview.png)

## セットアップ

macOS または Linux の Herdr TUI 0.9.5 以降に対応します。リポジトリのルートで Go 1.26 以降を使ってビルドし、Herdr にリンクします。

旧 ID `herdr-preview` でリンク済みの場合は、Herdr を起動した状態で `herdr plugin unlink herdr-preview` を実行してから、以下の手順で再登録してください。キーバインドなどに指定したアクション ID も `toripeeeeee.herdr-preview.open` に変更してください。

```sh
go build -o herdr-preview .
herdr plugin link "$PWD"
```

テキスト表示は Go の実行ファイルだけで使えます。ペイン内の画像表示（`i`）と別ウィンドウ（`w`）には、プラグインを実行するマシンに Google Chrome または Chromium が必要です。Python、Qt、Node.js、npm のインストールは不要です。

Mermaid 図は [go-mermaid](https://github.com/zkrebbekx/go-mermaid) を使ってローカルで SVG に変換します。Markdown の `mermaid` コードブロックと、HTML の `<pre class="mermaid">`、`<div class="mermaid">`、`<pre><code class="language-mermaid">` が対象です。Mermaid.js とは対応する構文やレイアウトが異なります。図を変換できない場合は定義文を表示します。

どちらの表示でも、ページ自身の JavaScript と外部 HTTP 通信を無効にしています。ローカルファイルは参照できるため、信頼できるファイルを開いてください。

### ペイン内で画像表示を使う場合

[Kitty Graphics に対応する端末](https://herdr.dev/tui/docs/configuration/#kitty-graphics)で Herdr を起動します。Herdr の `[terminal]` で `kitty_graphics` を無効にしている場合は `true` に戻してください。

1. HTML または Markdown を選び、Enter → `i` で画像表示に切り替えます。
2. ↑ / ↓、Page Up / Page Down、Home / End、マウスホイールでスクロールできます。`f` で広げると、幅に合わせて再描画します。
3. `Tab` でツリーに移動し、別のファイルを選べます。`i` でテキスト表示に戻ります。

ヘッドレス Chrome が表示範囲を画像に変換するため、文字の選択やリンクのクリックはできません。端末が画像表示に対応していない場合は、下にあるテキストがそのまま見えます。`i` をもう一度押すと画像の生成を停止します。

### 別ウィンドウを使う場合（WebView）

GUI 環境で `w` を押すと、Chrome のアプリモードで専用ウィンドウが開きます。普段のブラウザとは別の一時プロファイルを使います。文字の選択や拡大縮小ができ、リンク先への移動は無効です。

1. `./herdr-preview docs` を起動し、`mermaid.md` を選んで Enter を押します。
2. `w` で図を確認します。ファイルを編集したときや、別のファイルを選んだときは、再度 `w` を押すと開き直します。
3. Ctrl（macOS は ⌘）と `+` / `-` / `0` で拡大・縮小・リセットできます。別ウィンドウを閉じるには Ctrl+W（macOS は ⌘W）を使います。端末では `Esc` で別ウィンドウを閉じ、`q` で両方を終了します。

## 使い方

見たいワークスペースで次のアクションを実行します。

```sh
herdr plugin action invoke toripeeeeee.herdr-preview.open
```

Git worktree ではそのチェックアウトのルート、それ以外ではフォーカス中のペインの作業ディレクトリから開きます。

### ライブプレビュー

Markdown や HTML を開いて別のペインで保存すると、テキスト表示でも画像表示でもプレビューが自動で更新されます。ツリーの選択とフォーカスは変わりません。スクロール位置は維持し、文書が短くなって元の位置に戻れないときは末尾を表示します。

起動時は `自動ON` です。`a` で自動更新を止めるとフッターが `自動OFF` に変わり、もう一度押すと停止中の変更も反映します。`r` はどちらの状態でもツリーと文書を読み直して先頭に戻ります。

開いている文書のファイル情報を 150 ミリ秒ごとに確認し、連続した保存は変更が落ち着いてからまとめて反映します。参照先の CSS や画像だけを変更した場合は `r`、別ウィンドウを更新する場合は `w` を押してください。

### キー操作

| キー | 操作 |
| --- | --- |
| ↑ / ↓ | ツリー内を移動 |
| Enter | フォルダを展開・折りたたみ、またはファイルをプレビュー |
| Tab | ツリーとプレビューの間でフォーカスを移動 |
| ↑ / ↓、Page Up / Page Down | プレビューにフォーカスしてスクロール |
| i | ペイン内の画像表示とテキスト表示を切り替え |
| a | ペインの自動更新をオン・オフ（起動時はオン） |
| f | ツリーを隠してプレビューを拡大、もう一度押すと元に戻る |
| w | HTML または Markdown を別ウィンドウで開く |
| Esc | 端末から別ウィンドウを閉じる |
| b | 選択中の HTML を既定のブラウザで開く |
| r | ツリーと選択中のファイルを再読込 |
| q | プレビューを閉じる |

対象の拡張子は `.html`、`.htm`、`.md`、`.markdown`、`.mdown`、`.mkd` です。ペイン内で表示できるファイルは 1 MiB までで、Markdown の文字コードは UTF-8 に対応します。

Herdr にリンクする前に、任意のフォルダで操作を試すこともできます。

```sh
./herdr-preview testdata
```

## テスト

```sh
go test ./...
# Chrome または Chromium を使った描画テストを含める場合
HERDR_PREVIEW_TEST_CHROME=1 go test ./...
# GUI 環境で実際にプレビューウィンドウを開く場合
HERDR_PREVIEW_TEST_WINDOW=1 go test -run TestChromeWindow -count=1 ./...
```

## リリース

PR と `main` への push では、[CI](.github/workflows/ci.yml) が Linux と macOS でビルド、`go vet`、レース検出付きテストを実行します。さらに、Linux では `go mod tidy -diff` で依存関係を確認し、macOS ではヘッドレス Chrome で描画をテストします。

### 公開前の確認

1. `herdr-plugin.toml` の `version` に公開するバージョンを指定します。たとえば `version = "0.1.0"` なら、`go run ./scripts/check-release v0.1.0` でタグ名と照合できます。
2. 変更を `main` にマージしたら、GitHub の **Actions → Release → Run workflow** で `main` を選び、予定しているタグ名を入力します。手動実行ではバージョン照合と CI だけが走ります。タグの作成や公開は行いません。

### 公開

`git fetch origin main --tags` を実行し、`git rev-parse origin/main` が手動実行で検証したコミットと一致することを確認します。そのコミットに新しいタグを付け、タグだけを push します。以下は `v0.1.0` の例です。

```sh
git tag -a v0.1.0 -m "v0.1.0" origin/main &&
  git push origin refs/tags/v0.1.0
```

[Release](.github/workflows/release.yml) は、新しい `vX.Y.Z` タグの push でバージョンと CI を再確認します。公開直前にタグが検証済みのコミットを指していることを確認し、リリースノート付きの [GitHub Release](https://github.com/Wataru-Toriumi/herdr-preview/releases) を作成します。タグの移動や削除では公開しません。

公開した版は Herdr がタグのソースからビルドします。特定の版をインストールするには、公開済みのタグを `--ref` で指定します。

```sh
herdr plugin install Wataru-Toriumi/herdr-preview --ref v0.1.0
```
