# herdr-preview

Herdr のワークスペースをフォルダツリーでたどり、選んだ Markdown や HTML を隣に表示するプラグインです。HTML の見出し・段落・リスト・表はペイン内で読めます。CSS や画像を含むページ全体は、元のファイルをブラウザで開いて確認できます。

## スクリーンショット

**Markdown** · `docs/guide.md`

![左のフォルダツリーで選んだ guide.md の見出し、番号付きリスト、表が右のペインに表示されている](docs/images/herdr-markdown.png)

**HTML** · `site/index.html`

![左のフォルダツリーで選んだ index.html の見出し、公開ページの表、箇条書きが右のペインに表示されている](docs/images/herdr-html.png)

## セットアップ

macOS または Linux の Herdr TUI 0.9.5 以降に対応します。リポジトリのルートで Go 1.23 以降を使ってビルドし、Herdr にリンクします。

```sh
go build -o herdr-preview .
herdr plugin link "$PWD"
```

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
| b | 選択中の HTML を既定のブラウザで開く |
| r | ツリーと選択中のファイルを再読込 |
| q | プレビューを閉じる |

対象の拡張子は `.html`、`.htm`、`.md`、`.markdown`、`.mdown`、`.mkd` です。ペイン内で表示できるファイルは 1 MiB までで、Markdown の文字コードは UTF-8 に対応します。

Herdr にリンクする前に、任意のフォルダで操作を試すこともできます。

```sh
./herdr-preview .
```
