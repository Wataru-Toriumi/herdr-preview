"""Local, read-only preview. The page has no Python bridge."""
from pathlib import Path
import sys

from PySide6.QtCore import Qt, QUrl
from PySide6.QtGui import QKeySequence, QShortcut
from PySide6.QtWidgets import QApplication
from PySide6.QtWebEngineCore import (
    QWebEnginePage, QWebEngineScript, QWebEngineSettings, QWebEngineUrlRequestInterceptor,
)
from PySide6.QtWebEngineWidgets import QWebEngineView


class LocalOnly(QWebEngineUrlRequestInterceptor):
    def interceptRequest(self, info):
        if info.requestUrl().scheme() not in ("file", "data", "blob", "about"):
            info.block(True)


class PreviewPage(QWebEnginePage):
    def acceptNavigationRequest(self, url, kind, main_frame):
        return main_frame and url.isLocalFile() and url.toLocalFile() == self.source


# Run only the bundled renderer in an isolated JS world. Keep invalid diagrams
# as readable source and let other diagrams on the page render independently.
RENDER = """
;(async () => {
  const nodes = document.querySelectorAll('pre.mermaid, div.mermaid, pre > code.language-mermaid');
  mermaid.initialize({startOnLoad: false, securityLevel: 'strict', suppressErrorRendering: true});
  for (const [i, node] of Array.from(nodes).entries()) {
    const block = node.matches('code') ? node.parentElement : node;
    try {
      const {svg} = await mermaid.render('herdrDiagram' + i, node.textContent);
      const figure = document.createElement('div');
      figure.className = 'herdr-diagram';
      figure.innerHTML = svg;
      block.replaceWith(figure);
    } catch {
      block.title = 'Mermaid の構文を確認してください';
    }
  }
})();
"""


def preview(source):
    view = QWebEngineView()
    page = PreviewPage(view)
    page.source = str(source)
    view.setPage(page)
    page.local_only = LocalOnly(page)
    page.setUrlRequestInterceptor(page.local_only)
    page.settings().setDefaultTextEncoding("utf-8")
    page.settings().setAttribute(QWebEngineSettings.WebAttribute.JavascriptEnabled, False)
    view.setContextMenuPolicy(Qt.ContextMenuPolicy.NoContextMenu)
    view.resize(1040, 760)
    QShortcut(QKeySequence.StandardKey.Close, view, activated=view.close)
    QShortcut(QKeySequence("Esc"), view, activated=view.close)
    for key, delta in [("Ctrl++", .1), ("Ctrl+=", .1), ("Ctrl+-", -.1), ("Ctrl+0", 0)]:
        QShortcut(QKeySequence(key), view, activated=lambda d=delta:
                  view.setZoomFactor(max(.25, min(5, view.zoomFactor() + d)) if d else 1))

    def render(ok):
        if not ok:
            view.setWindowTitle("読み込みに失敗しました")
            return
        world = QWebEngineScript.ScriptWorldId.ApplicationWorld.value
        def draw(found):
            if found:
                bundle = Path(sys.prefix) / "mermaid.min.js"
                page.runJavaScript(bundle.read_text(encoding="utf8") + RENDER, world)

        page.runJavaScript("!!document.querySelector('pre.mermaid, div.mermaid, pre > code.language-mermaid')", world, draw)

    page.loadFinished.connect(render)
    view.load(QUrl.fromLocalFile(page.source))
    return view


def main():
    app = QApplication(["Herdr Preview"])
    view = preview(Path(sys.argv[1]))
    view.setWindowTitle(f"{sys.argv[2]} — Herdr Preview")
    view.show()
    return app.exec()


if __name__ == "__main__":
    sys.exit(main())
