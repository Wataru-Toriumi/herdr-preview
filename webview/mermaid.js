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
