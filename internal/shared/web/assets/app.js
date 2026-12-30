function escapeRegExp(string) {
  return string.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function escapeHtml(str) {
  return String(str).replace(/[&<>"']/g, (m) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#039;'
  }[m]));
}

function splitTextByQuery(text, query) {
  if (!query) {
    return text ? [{ text, isMatch: false }] : [];
  }
  const regex = new RegExp(escapeRegExp(query), 'gi');
  const parts = [];
  let lastIndex = 0;
  let match;
  while ((match = regex.exec(text)) !== null) {
    if (match[0].length === 0) {
      regex.lastIndex += 1;
      continue;
    }
    if (match.index > lastIndex) {
      parts.push({ text: text.slice(lastIndex, match.index), isMatch: false });
    }
    parts.push({ text: match[0], isMatch: true });
    lastIndex = match.index + match[0].length;
  }
  if (lastIndex < text.length) {
    parts.push({ text: text.slice(lastIndex), isMatch: false });
  }
  return parts;
}

function highlightText(text, query) {
  if (!query) return escapeHtml(text);
  return splitTextByQuery(String(text), query)
    .map((part) => (part.isMatch
      ? `<mark class="search-highlight">${escapeHtml(part.text)}</mark>`
      : escapeHtml(part.text)))
    .join('');
}

function sanitizeHtml(rawHtml, sanitizer) {
  const activeSanitizer = sanitizer !== undefined
    ? sanitizer
    : (typeof window !== 'undefined' ? window.DOMPurify : null);
  if (activeSanitizer && typeof activeSanitizer.sanitize === 'function') {
    return activeSanitizer.sanitize(rawHtml);
  }
  return escapeHtml(rawHtml);
}

function shouldHighlightCodeBlock(className) {
  if (!className) return true;
  const tokens = String(className).split(/\s+/);
  return !tokens.some((tok) => (
    tok === 'language-mermaid' ||
    tok === 'language-plantuml' ||
    tok === 'language-puml'
  ));
}

function prepareMermaidNodesForTheme(nodes) {
  nodes.forEach((node) => {
    if (node.dataset && node.dataset.source !== undefined) {
      node.removeAttribute('data-processed');
      node.textContent = node.dataset.source;
    }
  });
}

function renderOfflineFallback(content) {
  return `<div class="offline-warning">Markdown レンダラーが利用できないため、プレーンテキストとして表示しています。</div><pre><code>${escapeHtml(content)}</code></pre>`;
}

if (typeof document !== 'undefined') {
  document.addEventListener('DOMContentLoaded', () => {
    let currentPath = '';
    let currentQuery = '';

    const fileTree = document.getElementById('fileTree');
    const searchInput = document.getElementById('searchInput');
    const searchResults = document.getElementById('searchResults');
    const markdownBody = document.getElementById('markdownBody');
    const breadcrumb = document.getElementById('breadcrumb');
    const tocList = document.getElementById('tocList');
    const themeToggle = document.getElementById('themeToggle');
    const themeMenu = document.getElementById('themeMenu');
    let hljsTheme = document.getElementById('hljsTheme');

    const THEME_NAMES = {
      dark: 'Dark',
      light: 'Light',
      sepia: 'Sepia',
      cyber: 'Cyberpunk',
      system: 'Auto'
    };

    const HLJS_THEMES = {
      dark: {
        url: 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/github-dark.min.css',
        integrity: 'sha384-wH75j6z1lH97ZOpMOInqhgKzFkAInZPPSPlZpYKYTOqsaizPvhQZmAtLcPKXpLyH'
      },
      light: {
        url: 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/github.min.css',
        integrity: 'sha384-eFTL69TLRZTkNfYZOLM+G04821K1qZao/4QLJbet1pP4tcF+fdXq/9CdqAbWRl/L'
      },
      sepia: {
        url: 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/base16/solarized-light.min.css',
        integrity: 'sha384-rnjP0mbM8/cpKzcxL41jkXETTXZTqLAxYj/Xt5x4/j+UsOi1hseTJVw+YdXRbbbi'
      },
      cyber: {
        url: 'https://cdnjs.cloudflare.com/ajax/libs/highlight.js/11.9.0/styles/tokyo-night-dark.min.css',
        integrity: 'sha384-6PRNB60loRkq5oYgj0ETV33K0YsTUlab8qtfTGXhRgW5Nz1IpzS2zwj6UmlJEnyV'
      }
    };

    const MERMAID_THEMES = {
      dark: 'dark',
      light: 'default',
      sepia: 'neutral',
      cyber: 'dark'
    };

    const mediaQueryDark = window.matchMedia('(prefers-color-scheme: dark)');

    function getEffectiveTheme(setting) {
      if (setting === 'system') {
        return mediaQueryDark.matches ? 'dark' : 'light';
      }
      return setting || 'dark';
    }

    function updateHljsTheme(effectiveTheme) {
      if (!hljsTheme) return;
      const target = HLJS_THEMES[effectiveTheme] || HLJS_THEMES.dark;
      if (hljsTheme.getAttribute('href') === target.url) {
        return;
      }
      const nextLink = document.createElement('link');
      nextLink.id = 'hljsTheme';
      nextLink.rel = 'stylesheet';
      nextLink.href = target.url;
      nextLink.integrity = target.integrity;
      nextLink.crossOrigin = 'anonymous';
      hljsTheme.replaceWith(nextLink);
      hljsTheme = nextLink;
    }

    function applyTheme(selectedSetting) {
      const effectiveTheme = getEffectiveTheme(selectedSetting);

      // document attribute
      document.body.setAttribute('data-theme', effectiveTheme);

      // LocalStorage
      localStorage.setItem('pjdoc-theme', selectedSetting);

      // Active status in menu
      document.querySelectorAll('.theme-option').forEach(opt => {
        opt.classList.toggle('active', opt.dataset.themeValue === selectedSetting);
      });

      // Update label text in button
      const currentThemeNameEl = document.getElementById('currentThemeName');
      if (currentThemeNameEl) {
        currentThemeNameEl.textContent = THEME_NAMES[selectedSetting] || 'Dark';
      }

      // Update Highlight.js theme (recreate link element so integrity is verified for new URL)
      updateHljsTheme(effectiveTheme);

      // Update Mermaid default theme setting and re-render from saved sources
      if (window.mermaid) {
        mermaid.initialize({
          startOnLoad: false,
          theme: MERMAID_THEMES[effectiveTheme] || 'dark'
        });
        const mermaidNodes = markdownBody.querySelectorAll('.mermaid');
        if (mermaidNodes.length > 0) {
          prepareMermaidNodesForTheme(mermaidNodes);
          try {
            Promise.resolve(mermaid.run({ nodes: mermaidNodes })).catch((e) => {
              console.error('Mermaid theme update error:', e);
            });
          } catch (e) {
            console.error('Mermaid theme update error:', e);
          }
        }
      }
    }

    // Load saved theme or default to system
    const savedTheme = localStorage.getItem('pjdoc-theme') || 'system';
    applyTheme(savedTheme);

    // OS theme change listener for 'system' theme
    mediaQueryDark.addEventListener('change', () => {
      const currentSetting = localStorage.getItem('pjdoc-theme') || 'system';
      if (currentSetting === 'system') {
        applyTheme('system');
      }
    });

    // Toggle Menu
    themeToggle.addEventListener('click', (e) => {
      e.stopPropagation();
      const isHidden = themeMenu.classList.contains('hidden');
      if (isHidden) {
        themeMenu.classList.remove('hidden');
        themeToggle.setAttribute('aria-expanded', 'true');
      } else {
        themeMenu.classList.add('hidden');
        themeToggle.setAttribute('aria-expanded', 'false');
      }
    });

    // Theme option clicks
    document.querySelectorAll('.theme-option').forEach(btn => {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const themeValue = btn.dataset.themeValue;
        applyTheme(themeValue);
        themeMenu.classList.add('hidden');
        themeToggle.setAttribute('aria-expanded', 'false');
      });
    });

    // Close menu on outside click
    document.addEventListener('click', (e) => {
      if (!themeMenu.contains(e.target) && !themeToggle.contains(e.target)) {
        themeMenu.classList.add('hidden');
        themeToggle.setAttribute('aria-expanded', 'false');
      }
    });

    loadTree();

    let searchTimeout = null;
    searchInput.addEventListener('input', (e) => {
      clearTimeout(searchTimeout);
      currentQuery = e.target.value.trim();
      if (!currentQuery) {
        searchResults.classList.add('hidden');
        fileTree.classList.remove('hidden');
        if (markdownBody) {
          removeHighlights(markdownBody);
        }
        return;
      }

      searchTimeout = setTimeout(() => {
        performSearch(currentQuery);
        if (markdownBody) {
          highlightInElement(markdownBody, currentQuery);
        }
      }, 250);
    });

    async function loadTree() {
      try {
        const res = await fetch('/api/tree');
        const data = await res.json();
        fileTree.innerHTML = '';
        if (data && data.children) {
          renderTreeNodes(data.children, fileTree);
        }
      } catch (err) {
        console.error('Failed to load file tree:', err);
      }
    }

    function renderTreeNodes(nodes, container) {
      nodes.forEach(node => {
        const itemEl = document.createElement('div');
        itemEl.className = 'tree-item';

        const icon = node.isDir ? '📁' : '📄';
        itemEl.innerHTML = `<span>${icon}</span><span>${escapeHtml(node.name)}</span>`;

        if (!node.isDir) {
          itemEl.addEventListener('click', () => {
            document.querySelectorAll('.tree-item.active').forEach(el => el.classList.remove('active'));
            itemEl.classList.add('active');
            loadDocument(node.path);
          });
          container.appendChild(itemEl);
        } else {
          const dirWrapper = document.createElement('div');
          dirWrapper.appendChild(itemEl);

          const childrenContainer = document.createElement('div');
          childrenContainer.className = 'tree-children';
          renderTreeNodes(node.children, childrenContainer);

          itemEl.addEventListener('click', () => {
            childrenContainer.classList.toggle('hidden');
          });

          dirWrapper.appendChild(childrenContainer);
          container.appendChild(dirWrapper);
        }
      });
    }

    let plantumlServer = 'https://kroki.io';

    async function loadConfig() {
      try {
        const res = await fetch('/api/config');
        if (res.ok) {
          const config = await res.json();
          if (config.plantumlServer) {
            try {
              const parsed = new URL(config.plantumlServer);
              if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
                plantumlServer = config.plantumlServer;
              }
            } catch (_) {
              console.warn('Ignored invalid PlantUML server URL from config');
            }
          }
        }
      } catch (e) {
        console.warn('Failed to load server config, using default PlantUML server:', e);
      }
    }
    const configReady = loadConfig();

    async function loadDocument(path) {
      currentPath = path;
      breadcrumb.textContent = path;
      try {
        await configReady;
        const res = await fetch(`/api/document?path=${encodeURIComponent(path)}`);
        if (!res.ok) {
          markdownBody.innerHTML = `<div class="empty-state"><h2>Error</h2><p>ドキュメントの読み込みに失敗しました (${res.status})</p></div>`;
          return;
        }
        const data = await res.json();
        renderMarkdown(data.content);
      } catch (err) {
        console.error('Failed to load document:', err);
      }
    }

    function encode64(data) {
      let r = '';
      for (let i = 0; i < data.length; i += 3) {
        if (i + 2 < data.length) {
          r += append3bytes(data[i], data[i + 1], data[i + 2]);
        } else if (i + 1 < data.length) {
          r += append3bytes(data[i], data[i + 1], 0);
        } else {
          r += append3bytes(data[i], 0, 0);
        }
      }
      return r;
    }

    function encode6bit(b) {
      if (b < 10) return String.fromCharCode(48 + b);
      b -= 10;
      if (b < 26) return String.fromCharCode(65 + b);
      b -= 26;
      if (b < 26) return String.fromCharCode(97 + b);
      b -= 26;
      if (b === 0) return '-';
      if (b === 1) return '_';
      return '?';
    }

    function append3bytes(b1, b2, b3) {
      const c1 = b1 >> 2;
      const c2 = ((b1 & 0x3) << 4) | (b2 >> 4);
      const c3 = ((b2 & 0xF) << 2) | (b3 >> 6);
      const c4 = b3 & 0x3F;
      return encode6bit(c1 & 0x3F) + encode6bit(c2 & 0x3F) + encode6bit(c3 & 0x3F) + encode6bit(c4 & 0x3F);
    }

    function encodePlantUML(text) {
      if (!window.pako) return null;
      const textEncoder = new TextEncoder();
      const data = textEncoder.encode(text);
      const compressed = pako.deflateRaw(data, { level: 9 });
      return encode64(compressed);
    }

    function renderMarkdown(content) {
      if (!window.marked) {
        markdownBody.innerHTML = renderOfflineFallback(content);
        if (currentQuery) {
          highlightInElement(markdownBody, currentQuery);
        }
        generateTOC();
        return;
      }

      const rawHtml = marked.parse(content);
      markdownBody.innerHTML = sanitizeHtml(rawHtml);

      if (window.hljs) {
        markdownBody.querySelectorAll('pre code').forEach((block) => {
          if (shouldHighlightCodeBlock(block.className)) {
            hljs.highlightElement(block);
          }
        });
      }

      markdownBody.querySelectorAll('pre code.language-mermaid').forEach((block) => {
        const code = block.textContent;
        const mermaidContainer = document.createElement('div');
        mermaidContainer.className = 'mermaid';
        mermaidContainer.dataset.source = code;
        mermaidContainer.textContent = code;
        block.parentElement.replaceWith(mermaidContainer);
      });
      if (window.mermaid) {
        const mermaidNodes = markdownBody.querySelectorAll('.mermaid');
        if (mermaidNodes.length > 0) {
          try {
            Promise.resolve(mermaid.run({ nodes: mermaidNodes })).catch((e) => {
              console.error('Mermaid render error:', e);
            });
          } catch (e) {
            console.error('Mermaid render error:', e);
          }
        }
      }

      markdownBody.querySelectorAll('pre code.language-plantuml, pre code.language-puml').forEach((block) => {
        let code = block.textContent.trim();
        if (!code.startsWith('@start')) {
          code = `@startuml\n${code}\n@enduml`;
        }
        const encoded = encodePlantUML(code);
        if (encoded) {
          const baseUrl = plantumlServer.replace(/\/+$/, '');
          const imgUrl = `${baseUrl}/plantuml/svg/${encoded}`;

          const container = document.createElement('div');
          container.className = 'plantuml-container';

          const img = document.createElement('img');
          img.className = 'plantuml-diagram';
          img.src = imgUrl;
          img.alt = 'PlantUML Diagram';
          img.loading = 'lazy';
          img.onerror = () => {
            container.innerHTML = `<div class="plantuml-error">PlantUML ダイアグラムの描画に失敗しました。サーバー設定 (<code>${escapeHtml(baseUrl)}</code>) を確認してください。</div>`;
          };

          container.appendChild(img);
          block.parentElement.replaceWith(container);
        }
      });

      if (window.renderMathInElement) {
        renderMathInElement(markdownBody, {
          delimiters: [
            { left: '$$', right: '$$', display: true },
            { left: '$', right: '$', display: false },
            { left: '\\(', right: '\\)', display: false },
            { left: '\\[', right: '\\]', display: true }
          ]
        });
      }

      // ドキュメント読み込み時に現在検索中のキーワードがあれば本文内をハイライト
      if (currentQuery) {
        highlightInElement(markdownBody, currentQuery);
      }

      generateTOC();
    }

    function generateTOC() {
      tocList.innerHTML = '';
      const headings = markdownBody.querySelectorAll('h1, h2, h3');
      headings.forEach((heading, idx) => {
        const id = `heading-${idx}`;
        heading.id = id;

        const link = document.createElement('a');
        link.href = `#${id}`;
        link.className = `toc-link depth-${heading.tagName.charAt(1)}`;
        link.textContent = heading.textContent;

        link.addEventListener('click', (e) => {
          e.preventDefault();
          heading.scrollIntoView({ behavior: 'smooth' });
        });

        tocList.appendChild(link);
      });
    }

    async function performSearch(query) {
      try {
        const res = await fetch(`/api/search?q=${encodeURIComponent(query)}`);
        const results = await res.json();

        searchResults.innerHTML = '';
        if (!results || results.length === 0) {
          searchResults.innerHTML = '<div class="search-item-snippet">該当する結果はありませんでした</div>';
        } else {
          results.forEach(res => {
            const item = document.createElement('div');
            item.className = 'search-item';
            const highlightedPath = highlightText(res.path, query);
            const highlightedSnippet = res.snippet ? highlightText(res.snippet, query) : '';

            item.innerHTML = `
              <div class="search-item-file">${highlightedPath} ${res.lineNumber ? `(L${res.lineNumber})` : ''}</div>
              ${highlightedSnippet ? `<div class="search-item-snippet">${highlightedSnippet}</div>` : ''}
            `;
            item.addEventListener('click', () => {
              loadDocument(res.path);
            });
            searchResults.appendChild(item);
          });
        }

        fileTree.classList.add('hidden');
        searchResults.classList.remove('hidden');
      } catch (err) {
        console.error('Search failed:', err);
      }
    }

    // DOM内テキストノードハイライト関数
    function highlightInElement(element, query) {
      removeHighlights(element);
      if (!query) return;

      const testRegex = new RegExp(escapeRegExp(query), 'i');
      const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT, {
        acceptNode: (node) => {
          if (!node.nodeValue.trim()) return NodeFilter.FILTER_REJECT;
          if (node.parentElement && (
            node.parentElement.tagName === 'SCRIPT' ||
            node.parentElement.tagName === 'STYLE' ||
            node.parentElement.classList.contains('search-highlight')
          )) {
            return NodeFilter.FILTER_REJECT;
          }
          return NodeFilter.FILTER_ACCEPT;
        }
      });

      const nodesToReplace = [];
      while (walker.nextNode()) {
        const node = walker.currentNode;
        if (testRegex.test(node.nodeValue)) {
          nodesToReplace.push(node);
        }
      }

      let firstMatch = null;
      nodesToReplace.forEach(node => {
        const parent = node.parentNode;
        const fragment = document.createDocumentFragment();
        const parts = splitTextByQuery(node.nodeValue, query);

        parts.forEach(part => {
          if (part.isMatch) {
            const mark = document.createElement('mark');
            mark.className = 'search-highlight';
            mark.textContent = part.text;
            fragment.appendChild(mark);
            if (!firstMatch) firstMatch = mark;
          } else {
            fragment.appendChild(document.createTextNode(part.text));
          }
        });

        parent.replaceChild(fragment, node);
      });

      if (firstMatch) {
        firstMatch.scrollIntoView({ behavior: 'smooth', block: 'center' });
      }
    }

    function removeHighlights(element) {
      element.querySelectorAll('mark.search-highlight').forEach(mark => {
        const parent = mark.parentNode;
        parent.replaceChild(document.createTextNode(mark.textContent), mark);
        parent.normalize();
      });
    }

    const eventSource = new EventSource('/api/events');
    eventSource.onmessage = (e) => {
      if (e.data === 'reload') {
        loadTree();
        if (currentPath) {
          loadDocument(currentPath);
        }
      }
    };
  });
}

if (typeof module !== 'undefined' && module.exports) {
  module.exports = {
    escapeRegExp,
    escapeHtml,
    splitTextByQuery,
    highlightText,
    sanitizeHtml,
    shouldHighlightCodeBlock,
    prepareMermaidNodesForTheme,
    renderOfflineFallback
  };
}
