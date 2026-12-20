"""Run with webview/.venv/bin/python webview/test_preview.py."""
import tempfile
from pathlib import Path
import unittest

from PySide6.QtTest import QTest
from PySide6.QtWidgets import QApplication

from preview import preview


class TestPreview(unittest.TestCase):
    def test_local_rendering(self):
        app = QApplication.instance() or QApplication([])
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            (root / "local.css").write_text("body { color: rgb(18, 52, 86) }")
            (root / "image.svg").write_text(
                '<svg xmlns="http://www.w3.org/2000/svg" width="35" height="10"></svg>')
            source = root / "例 #1.html"
            source.write_text("""<!doctype html><link rel="stylesheet" href="local.css">
                <img src="image.svg">
                <pre class="mermaid">not-a-diagram</pre>
                <div class="mermaid">flowchart LR
                A--&gt;B</div>
                <pre><code class="language-mermaid">sequenceDiagram
                Alice-&gt;&gt;Bob: Hello</code></pre>
                <script>document.body.replaceChildren()</script>""", encoding="utf8")
            view = preview(source)
            view.show()
            results = []
            for _ in range(100):
                QTest.qWait(100)
                view.page().runJavaScript("""
                  [document.querySelectorAll('.herdr-diagram svg').length,
                   document.querySelector('pre.mermaid')?.textContent,
                   document.body && getComputedStyle(document.body).color,
                   document.images[0]?.naturalWidth].join('|')
                """, 1, results.append)
                if results and results[-1].startswith('2|'):
                    break
            view.close()
            app.processEvents()
            self.assertTrue(results)
            self.assertEqual(results[-1], "2|not-a-diagram|rgb(18, 52, 86)|35")


if __name__ == "__main__":
    unittest.main()
