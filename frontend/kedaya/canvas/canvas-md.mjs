/**
 * Render Markdown safely using pure DOM construction (textContent only, never innerHTML).
 */
export function renderMarkdownSafe(container, text, { copyLabel = 'Copy', copiedLabel = 'Copied' } = {}) {
  container.replaceChildren();
  const source = String(text || '').replace(/\r\n/g, '\n');
  if (!source.trim()) return;

  const lines = source.split('\n');
  let i = 0;
  let listEl = null;
  let listTag = '';

  const flushList = () => {
    if (listEl) {
      container.append(listEl);
      listEl = null;
      listTag = '';
    }
  };

  while (i < lines.length) {
    const line = lines[i];

    // Fenced code block
    const fence = line.match(/^```([a-zA-Z0-9_+-]*)\s*$/);
    if (fence) {
      flushList();
      const lang = fence[1] || '';
      const codeLines = [];
      i++;
      while (i < lines.length && !/^```\s*$/.test(lines[i])) {
        codeLines.push(lines[i]);
        i++;
      }
      i++; // skip closing ```
      const wrap = document.createElement('div');
      wrap.className = 'md-code-block';
      const head = document.createElement('div');
      head.className = 'md-code-head';
      const langEl = document.createElement('span');
      langEl.textContent = lang || 'code';
      const copyBtn = document.createElement('button');
      copyBtn.type = 'button';
      copyBtn.className = 'md-copy-btn';
      copyBtn.textContent = copyLabel;
      const codeText = codeLines.join('\n');
      copyBtn.addEventListener('click', async event => {
        event.stopPropagation();
        try {
          await navigator.clipboard.writeText(codeText);
          copyBtn.textContent = copiedLabel;
          setTimeout(() => { copyBtn.textContent = copyLabel; }, 1200);
        } catch { /* clipboard unavailable */ }
      });
      head.append(langEl, copyBtn);
      const pre = document.createElement('pre');
      const code = document.createElement('code');
      code.textContent = codeText;
      pre.append(code);
      wrap.append(head, pre);
      container.append(wrap);
      continue;
    }

    // Blank line
    if (!line.trim()) {
      flushList();
      i++;
      continue;
    }

    // Heading
    const heading = line.match(/^(#{1,4})\s+(.+)$/);
    if (heading) {
      flushList();
      const el = document.createElement(`h${Math.min(4, heading[1].length + 1)}`);
      el.className = 'md-heading';
      appendInline(el, heading[2]);
      container.append(el);
      i++;
      continue;
    }

    // Blockquote
    const quote = line.match(/^>\s?(.*)$/);
    if (quote) {
      flushList();
      const bq = document.createElement('blockquote');
      bq.className = 'md-quote';
      appendInline(bq, quote[1]);
      container.append(bq);
      i++;
      continue;
    }

    // Unordered / Ordered list
    const ul = line.match(/^\s*[-*+]\s+(.+)$/);
    const ol = line.match(/^\s*\d+\.\s+(.+)$/);
    if (ul || ol) {
      const neededTag = ul ? 'ul' : 'ol';
      if (!listEl || listTag !== neededTag) {
        flushList();
        listTag = neededTag;
        listEl = document.createElement(neededTag);
        listEl.className = 'md-list';
      }
      const li = document.createElement('li');
      appendInline(li, (ul || ol)[1]);
      listEl.append(li);
      i++;
      continue;
    }

    // Paragraph
    flushList();
    const p = document.createElement('p');
    p.className = 'md-p';
    appendInline(p, line);
    container.append(p);
    i++;
  }
  flushList();
}

function appendInline(parent, text) {
  const tokenRegex = /(`[^`]+`|\*\*[^*]+\*\*|\[[^\]]+\]\(https?:\/\/[^)\s]+\))/g;
  let last = 0;
  for (const match of text.matchAll(tokenRegex)) {
    if (match.index > last) {
      parent.append(document.createTextNode(text.slice(last, match.index)));
    }
    const token = match[0];
    if (token.startsWith('`')) {
      const code = document.createElement('code');
      code.className = 'md-inline-code';
      code.textContent = token.slice(1, -1);
      parent.append(code);
    } else if (token.startsWith('**')) {
      const strong = document.createElement('strong');
      strong.textContent = token.slice(2, -2);
      parent.append(strong);
    } else if (token.startsWith('[')) {
      const parts = token.match(/^\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)$/);
      if (parts) {
        const a = document.createElement('a');
        a.href = parts[2];
        a.target = '_blank';
        a.rel = 'noopener noreferrer';
        a.textContent = parts[1];
        parent.append(a);
      } else {
        parent.append(document.createTextNode(token));
      }
    }
    last = match.index + token.length;
  }
  if (last < text.length) {
    parent.append(document.createTextNode(text.slice(last)));
  }
}
