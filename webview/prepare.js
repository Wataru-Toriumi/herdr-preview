// Both preview engines load the original file so relative URLs and encodings
// keep working. Only documents without author styling get the reading theme.
((css) => {
  const styled = document.querySelector(
    'style, link[rel~="stylesheet" i], [style], [bgcolor], [background], body[text], font[color]'
  );
  if (!styled && document.head && document.body instanceof HTMLBodyElement) {
    const style = document.createElement('style');
    style.textContent = css;
    document.head.append(style);
    if (style.sheet) document.documentElement.setAttribute('data-herdr-html', '');
  }
  return !!document.querySelector('pre.mermaid, div.mermaid, pre > code.language-mermaid');
})
