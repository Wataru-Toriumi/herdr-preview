# herdr-preview

Herdr のワークスペースをフォルダツリーでたどり、選んだ Markdown や HTML を隣に表示するプラグインです。HTML は見出し、表、引用、コード、リンクなどを端末向けに描画します。表はペインの幅に合わせて折り返し、幅が足りない場合や結合セルがある場合は行ごとに表示します。

ペイン内では JavaScript を実行せず、CSS や外部画像も読み込みません。画像には代替テキストを表示します。`w` キーで別ウィンドウに WebView を開くと、ローカルの CSS や画像、Mermaid 図も確認できます。JavaScript が必要な HTML は `b` キーでブラウザに送れます。

## スクリーンショット

**Markdown** · `docs/guide.md`

![左のフォルダツリーで選んだ guide.md の見出し、番号付きリスト、表が右のペインに表示されている](docs/images/herdr-markdown.png)

**HTML** · [`testdata/report.html`](testdata/report.html)（端末シミュレーションでの表示例）

![右のペインに見出し、状態の表、引用、リンク、コードを色分けして表示](docs/images/html-pane.png)

**WebView** · [`docs/mermaid.md`](docs/mermaid.md)（Qt WebEngine での描画例）

![Markdown のフローチャートとキー操作の表を別ウィンドウに表示](docs/images/webview.png)

## セットアップ

macOS または Linux の Herdr TUI 0.9.5 以降に対応します。リポジトリのルートで Go 1.23 以降を使ってビルドし、Herdr にリンクします。

```sh
go build -o herdr-preview .
herdr plugin link "$PWD"
```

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
# WebView のセットアップ後
webview/.venv/bin/python webview/test_preview.py
```

Linux の画面がない環境では、WebView のテストに `QT_QPA_PLATFORM=offscreen` を指定できます。
