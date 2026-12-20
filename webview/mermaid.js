;(async () => {
  const nodes = document.querySelectorAll('pre.mermaid, div.mermaid, pre > code.language-mermaid');
  const options = {startOnLoad: false, securityLevel: 'strict', suppressErrorRendering: true};
  if (document.documentElement.matches('[data-herdr-markdown], [data-herdr-html]')) {
    options.theme = 'base';
    options.themeVariables = {
      darkMode: true, background: '#18212d', fontFamily: 'system-ui, sans-serif',
      primaryColor: '#163b40', primaryBorderColor: '#52caba', primaryTextColor: '#e0fff9',
      secondaryColor: '#233858', tertiaryColor: '#263447',
      lineColor: '#96b9e4', edgeLabelBackground: '#18212d', textColor: '#dae6f5',
    };
  }
  mermaid.initialize(options);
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
