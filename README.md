# herdr-preview

Herdr のフォルダツリーから Markdown や HTML を開き、隣のペインでプレビューできます。保存すると、スクロール位置を保ったまま表示が更新されます。

![Herdr の左側にフォルダツリー、右側に Markdown の Mermaid 図とキー操作の表を表示](docs/images/kitty-markdown.png)

## インストール

macOS と Linux に対応しています。Herdr TUI 0.9.5 以降と Go 1.26 以降が必要です。

Herdr は指定したタグのソースからプラグインをビルドしてインストールします。

```sh
herdr plugin install Wataru-Toriumi/herdr-preview --ref v0.1.0
```

## プレビューを開く

対象のワークスペースで次のコマンドを実行します。

```sh
herdr plugin action invoke toripeeeeee.herdr-preview.open
```

`↑` / `↓` でファイルを選び、`Enter` で開きます。フォルダツリーとプレビューの切り替えには `Tab`、終了には `q` を使います。

画像や Mermaid 図を見るには Google Chrome または Chromium が必要です。Kitty Graphics 対応端末では `i` でペイン内に、GUI 環境では `w` で別ウィンドウに表示できます。

## ドキュメント

- [使い方とキー操作](docs/usage.md) — ライブプレビュー、表示方法、対応ファイル
- [スクリーンショット](docs/screenshots.md) — ペイン内の画像表示、テキスト表示、別ウィンドウ
- [開発とリリース](docs/development.md) — ローカルビルド、旧 ID からの移行、テスト、公開手順
