# herdr-preview

Herdr のワークスペースをフォルダツリーでたどり、選んだ Markdown や HTML を隣に表示するプラグインです。HTML は見出し、表、引用、コード、リンクなどを端末向けに描画します。表はペインの幅に合わせて折り返し、幅が足りない場合や結合セルがある場合は行ごとに表示します。

通常はテキストで表示し、画像には代替テキストを使います。ファイルを開いて `i` を押すと、ローカルの CSS や画像、Mermaid 図を含むページを同じペインで確認できます。`w` で別ウィンドウの WebView を開けます。JavaScript が必要な HTML は `b` でブラウザに送れます。

画像表示と WebView では、スタイル指定のない HTML に Markdown と共通のダークテーマを適用します。`<style>`、スタイルシートへのリンク、`style` 属性などがあるページでは、元のデザインを優先します。HTML ファイル自体は書き換えません。

## スクリーンショット

### ペイン内の画像表示（Kitty Graphics）

macOS の kitty 0.51.1 で Herdr 0.9.5 を起動し、ファイルを開いて `i` を押したときの画面です。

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

[`docs/mermaid.md`](docs/mermaid.md)（Qt WebEngine での描画例）

![Markdown のフローチャートとキー操作の表を別ウィンドウに表示](docs/images/webview.png)

## セットアップ

macOS または Linux の Herdr TUI 0.9.5 以降に対応します。リポジトリのルートで Go 1.23 以降を使ってビルドし、Herdr にリンクします。

```sh
go build -o herdr-preview .
herdr plugin link "$PWD"
```

### ペイン内で画像表示を使う場合

[Kitty Graphics に対応する端末](https://herdr.dev/tui/docs/configuration/#kitty-graphics)で Herdr を起動します。プラグインを実行するマシンには Google Chrome または Chromium が必要です。Herdr の `[terminal]` で `kitty_graphics` を無効にしている場合は `true` に戻してください。

1. HTML または Markdown を選び、Enter → `i` で画像表示に切り替えます。
2. ↑ / ↓、Page Up / Page Down、Home / End、マウスホイールでスクロールできます。`f` で広げると、幅に合わせて再描画します。
3. `Tab` でツリーに移動し、別のファイルを選べます。`r` で変更を読み込み、`i` でテキスト表示に戻ります。

ヘッドレス Chrome が表示範囲を画像に変換するため、文字の選択やリンクのクリックはできません。ページの JavaScript と外部 HTTP 通信は無効です。端末が画像表示に対応していない場合は、下にあるテキストがそのまま見えます。`i` をもう一度押すと画像の生成を停止します。

Mermaid 図も表示する場合は、プラグインのルートで次のコマンドを一度実行します。WebView をセットアップ済みの場合は、その Mermaid を共用できます。

```sh
npm install --prefix webview --no-save --package-lock=false --ignore-scripts mermaid@13.0.0
./herdr-preview docs
```

`mermaid.md` を選び、Enter → `i` で図を確認できます。

### WebView を使う場合

[Herdr のプラグイン API v1](https://herdr.dev/docs/plugins/) は端末ペインを提供します。WebView はプラグインを実行しているマシン上の **別ウィンドウ** に表示します。GUI がない環境では端末プレビューを利用できます。

GUI と Python 3.10〜3.15（venv・pip を含む）がある環境で、初回のみプラグインのルートで実行します。Qt WebEngine の配布対象は macOS 14 以降、Linux x86_64（glibc 2.34 以降）および Linux arm64（glibc 2.39 以降）です。

```sh
python3 -I webview/setup.py
```

セットアップは `webview/.venv` に PySide6 WebEngine と Mermaid をダウンロードします。プラグインの実行ファイルと `webview/` は同じディレクトリに置いてください。端末表示のみなら Python は不要です。

1. `./herdr-preview docs` を起動し、`mermaid.md` を選んで Enter を押します。
2. `w` で WebView を開きます。別のファイルを選んで `w` を押すと前のウィンドウを閉じて開き直します。編集後も `w` で再表示します。
3. WebView では Ctrl（macOS は ⌘）と `+` / `-` / `0` で拡大・縮小・リセット、Esc で閉じます。端末で `q` を押すと両方を終了します。

Markdown の `mermaid` コードブロックと、HTML の `<pre class="mermaid">`、`<div class="mermaid">`、`<pre><code class="language-mermaid">` を SVG に変換します。構文エラー時は定義文を残します。

WebView はローカルの参照先を読み込めるので、信頼できるファイルに使ってください。ページの JavaScript、外部ネットワークへのリクエスト、他のページへの移動は無効です。Mermaid はインストール済みのスクリプトを分離して実行し、外部サービスには送信しません。

## 使い方

見たいワークスペースで次のアクションを実行します。

```sh
herdr plugin action invoke herdr-preview.open
```

Git worktree ではそのチェックアウトのルート、それ以外ではフォーカス中のペインの作業ディレクトリから開きます。

| キー | 操作 |
| --- | --- |
| ↑ / ↓ | ツリー内を移動 |
| Enter | フォルダを展開・折りたたみ、またはファイルをプレビュー |
| Tab | ツリーとプレビューの間でフォーカスを移動 |
| ↑ / ↓、Page Up / Page Down | プレビューにフォーカスしてスクロール |
| i | ペイン内の画像表示とテキスト表示を切り替え |
| f | ツリーを隠してプレビューを拡大、もう一度押すと元に戻る |
| w | HTML または Markdown を WebView で開く（要セットアップ） |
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
# WebView のセットアップ後
webview/.venv/bin/python webview/test_preview.py
```

Linux の画面がない環境では、WebView のテストに `QT_QPA_PLATFORM=offscreen` を指定できます。
