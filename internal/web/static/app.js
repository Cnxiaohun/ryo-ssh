(() => {
  const I18N = window.RyoI18n || {
    t: (k) => k,
    setLang: () => 'zh',
    applyDOM: () => {},
  };
  const t = (k, v) => I18N.t(k, v);

  const TERM_THEMES = {
    'tokyo-night': {
      background: '#11131d',
      foreground: '#c0caf5',
      cursor: '#7aa2f7',
      selectionBackground: 'rgba(122, 162, 247, 0.25)',
      black: '#15161e', red: '#f7768e', green: '#9ece6a', yellow: '#e0af68',
      blue: '#7aa2f7', magenta: '#bb9af7', cyan: '#7dcfff', white: '#a9b1d6',
    },
    'obsidian': {
      background: '#0b0e14',
      foreground: '#e6edf7',
      cursor: '#10b981',
      selectionBackground: 'rgba(16, 185, 129, 0.24)',
      black: '#0f141c', red: '#f43f5e', green: '#10b981', yellow: '#f59e0b',
      blue: '#38bdf8', magenta: '#c084fc', cyan: '#2dd4bf', white: '#e2e8f0',
    },
    'catppuccin': {
      background: '#1e1e2e',
      foreground: '#cdd6f4',
      cursor: '#f5e0dc',
      selectionBackground: 'rgba(137, 180, 250, 0.25)',
      black: '#45475a', red: '#f38ba8', green: '#a6e3a1', yellow: '#f9e2af',
      blue: '#89b4fa', magenta: '#f5c2e7', cyan: '#94e2d5', white: '#bac2de',
    },
    'dracula': {
      background: '#1b1d29',
      foreground: '#f8f8f2',
      cursor: '#ff79c6',
      selectionBackground: 'rgba(189, 147, 249, 0.28)',
      black: '#21222c', red: '#ff5555', green: '#50fa7b', yellow: '#f1fa8c',
      blue: '#bd93f9', magenta: '#ff79c6', cyan: '#8be9fd', white: '#f8f8f2',
    },
    'nord': {
      background: '#242933',
      foreground: '#eceff4',
      cursor: '#88c0d0',
      selectionBackground: 'rgba(136, 192, 208, 0.25)',
      black: '#3b4252', red: '#bf616a', green: '#a3be8c', yellow: '#ebcb8b',
      blue: '#81a1c1', magenta: '#b48ead', cyan: '#88c0d0', white: '#e5e9f0',
    },
    'github-light': {
      background: '#ffffff',
      foreground: '#24292f',
      cursor: '#0969da',
      cursorAccent: '#ffffff',
      selectionBackground: 'rgba(9, 105, 218, 0.18)',
      black: '#24292f', red: '#cf222e', green: '#116329', yellow: '#4d2d00',
      blue: '#0969da', magenta: '#8250df', cyan: '#1b7c83', white: '#6e7781',
      brightBlack: '#57606a', brightRed: '#a40e26', brightGreen: '#1a7f37', brightYellow: '#633c01',
      brightBlue: '#218bff', brightMagenta: '#a475f9', brightCyan: '#3192aa', brightWhite: '#8c959f',
    },
    'catppuccin-latte': {
      background: '#eff1f5',
      foreground: '#4c4f69',
      cursor: '#dc8a78',
      cursorAccent: '#eff1f5',
      selectionBackground: 'rgba(30, 102, 245, 0.18)',
      black: '#5c5f77', red: '#d20f39', green: '#40a02b', yellow: '#df8e1d',
      blue: '#1e66f5', magenta: '#ea76cb', cyan: '#179299', white: '#acb0be',
      brightBlack: '#6c6f85', brightRed: '#d20f39', brightGreen: '#40a02b', brightYellow: '#df8e1d',
      brightBlue: '#1e66f5', brightMagenta: '#ea76cb', brightCyan: '#179299', brightWhite: '#bcc0cc',
    },
    'solarized-light': {
      background: '#fdf6e3',
      foreground: '#586e75',
      cursor: '#586e75',
      cursorAccent: '#fdf6e3',
      selectionBackground: 'rgba(38, 139, 210, 0.18)',
      black: '#073642', red: '#dc322f', green: '#859900', yellow: '#b58900',
      blue: '#268bd2', magenta: '#d33682', cyan: '#2aa198', white: '#eee8d5',
      brightBlack: '#002b36', brightRed: '#cb4b16', brightGreen: '#586e75', brightYellow: '#657b83',
      brightBlue: '#839496', brightMagenta: '#6c71c4', brightCyan: '#93a1a1', brightWhite: '#fdf6e3',
    },
    'one-light': {
      background: '#fafafa',
      foreground: '#383a42',
      cursor: '#526fff',
      cursorAccent: '#fafafa',
      selectionBackground: 'rgba(82, 111, 255, 0.18)',
      black: '#383a42', red: '#e45649', green: '#50a14f', yellow: '#c18401',
      blue: '#4078f2', magenta: '#a626a4', cyan: '#0184bc', white: '#a0a1a7',
      brightBlack: '#696c77', brightRed: '#e45649', brightGreen: '#50a14f', brightYellow: '#c18401',
      brightBlue: '#4078f2', brightMagenta: '#a626a4', brightCyan: '#0184bc', brightWhite: '#d0d0d0',
    },
  };
  const LIGHT_TERM_THEMES = new Set(['github-light', 'catppuccin-latte', 'solarized-light', 'one-light']);

  const SVG = {
    server: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><rect x="2" y="3" width="20" height="8" rx="2"/><rect x="2" y="13" width="20" height="8" rx="2"/><line x1="6" y1="7" x2="6.01" y2="7"/><line x1="6" y1="17" x2="6.01" y2="17"/></svg>',
    key: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="m21 2-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0 3 3L22 7l-3-3m-3.5 3.5L19 4"/></svg>',
    lock: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>',
    edit: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>',
    trash: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>',
    folder: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.93a2 2 0 0 1-1.66-.9l-.82-1.2A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13c0 1.1.9 2 2 2Z"/></svg>',
    file: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>',
    download: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>',
    zap: '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>',
    refresh: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="23 4 23 10 17 10"/><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/></svg>',
    rename: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/></svg>',
    plus: '<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>',
  };

  // Built-in OS & infra vector icon pack (zero external dependencies)
  const HOST_ICONS = [
    {
      id: '',
      label: '自动',
      bg: 'rgba(148, 163, 184, 0.14)',
      fg: '#94a3b8',
      svg: SVG.server,
    },
    {
      id: 'linux',
      label: 'Linux',
      bg: 'rgba(245, 158, 11, 0.15)',
      fg: '#fbbf24',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3c-2.5 0-4 1.8-4 4.5 0 1.4-.6 2.5-1.6 3.7C5.2 12.7 4.5 14.5 5 16.5c.4 1.6 1.5 2.5 3 2.8h8c1.5-.3 2.6-1.2 3-2.8.5-2-.2-3.8-1.4-5.3-1-1.2-1.6-2.3-1.6-3.7C16 4.8 14.5 3 12 3Z"/><circle cx="10.3" cy="7.3" r="0.7" fill="currentColor"/><circle cx="13.7" cy="7.3" r="0.7" fill="currentColor"/><path d="M10.5 9.5c1 .8 2 .8 3 0"/><path d="M8 19.5 6.5 21"/><path d="M16 19.5 17.5 21"/></svg>',
    },
    {
      id: 'ubuntu',
      label: 'Ubuntu',
      bg: 'rgba(233, 84, 32, 0.16)',
      fg: '#f97316',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="5.5"/><circle cx="12" cy="4" r="1.7" fill="currentColor"/><circle cx="5.1" cy="16" r="1.7" fill="currentColor"/><circle cx="18.9" cy="16" r="1.7" fill="currentColor"/></svg>',
    },
    {
      id: 'debian',
      label: 'Debian',
      bg: 'rgba(215, 10, 83, 0.16)',
      fg: '#f43f5e',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><path d="M12.5 13.5c-1.1 0-1.9-.9-1.9-2 0-1.6 1.3-2.9 3-2.9 2.4 0 4.2 2 4.2 4.4 0 3.3-2.7 5.8-6 5.8-4.2 0-7.5-3.4-7.5-7.6C4.3 6.3 8.1 3 12.8 3c3.9 0 6.9 2.4 7.7 5.8"/></svg>',
    },
    {
      id: 'redhat',
      label: 'Red Hat',
      bg: 'rgba(238, 0, 0, 0.16)',
      fg: '#ef4444',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7.5 12.5 9.2 7c.3-.9 1.2-1.4 2.1-1.1l1.5.5 1.4-.5c.9-.3 1.8.2 2.1 1.1l1.2 4.8"/><path d="M3.5 14.5c2.2 2.5 5.4 3.8 8.8 3.8 4.4 0 8.2-2.1 8.2-4.6 0-1.1-.8-2-2.1-2.5-1.9 1.3-4.3 2-6.9 2-3.1 0-5.8-1-8-2.6-.9.6-1.3 2.3 0 3.9Z"/></svg>',
    },
    {
      id: 'fedora',
      label: 'Fedora',
      bg: 'rgba(60, 110, 180, 0.18)',
      fg: '#60a5fa',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round"><path d="M12 3a9 9 0 0 0-9 9v6a3 3 0 0 0 3 3h6a9 9 0 0 0 0-18Z"/><path d="M14.5 8.5a2.3 2.3 0 0 0-2.5 2.3V15a2.5 2.5 0 0 1-5 0 2.5 2.5 0 0 1 2.5-2.5H15"/></svg>',
    },
    {
      id: 'centos',
      label: 'CentOS/Rocky',
      bg: 'rgba(16, 185, 129, 0.16)',
      fg: '#34d399',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><polygon points="12 2 21 7 21 17 12 22 3 17 3 7"/><path d="M12 2v20"/><path d="M3 7l18 10"/><path d="M21 7 3 17"/></svg>',
    },
    {
      id: 'arch',
      label: 'Arch',
      bg: 'rgba(23, 147, 209, 0.16)',
      fg: '#38bdf8',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linejoin="round"><path d="M12 3 4 20c2.2-1.4 4.3-2 6-2v-3a2 2 0 1 1 4 0v3c1.7 0 3.8.6 6 2L12 3Z"/></svg>',
    },
    {
      id: 'alpine',
      label: 'Alpine',
      bg: 'rgba(13, 89, 127, 0.2)',
      fg: '#7dd3fc',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><polygon points="12 3 21 8.5 21 15.5 12 21 3 15.5 3 8.5"/><path d="m6.5 14.5 4-4.5 3 3 2-2 2.5 3.5"/></svg>',
    },
    {
      id: 'fnos',
      label: '飞牛 / NAS',
      bg: 'rgba(16, 185, 129, 0.18)',
      fg: '#10b981',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><line x1="9" y1="4" x2="9" y2="20"/><line x1="15" y1="4" x2="15" y2="20"/><circle cx="6" cy="16" r="0.8" fill="currentColor"/><circle cx="12" cy="16" r="0.8" fill="currentColor"/><circle cx="18" cy="16" r="0.8" fill="currentColor"/></svg>',
    },
    {
      id: 'docker',
      label: 'Docker',
      bg: 'rgba(36, 150, 237, 0.16)',
      fg: '#38bdf8',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><rect x="5" y="9" width="3" height="3"/><rect x="9" y="9" width="3" height="3"/><rect x="13" y="9" width="3" height="3"/><rect x="9" y="5" width="3" height="3"/><path d="M2 14h17c1.5 0 2.5-.8 3-2-.8-.5-2-.4-2.5.2-.1-1.5-.9-2.5-1.7-3.1-.7.9-.9 2-.5 3.1H2c0 4 2.8 7 8.5 7 5.5 0 9.5-2.6 11-6.2"/></svg>',
    },
    {
      id: 'k8s',
      label: 'K8s',
      bg: 'rgba(50, 108, 229, 0.18)',
      fg: '#60a5fa',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><polygon points="12 2 20 6 22 14 17 21 7 21 2 14 4 6"/><circle cx="12" cy="12" r="3"/><path d="M12 5v4"/><path d="m18 9-3.5 2"/><path d="m6 9 3.5 2"/><path d="m15.5 14 2.5 3.5"/><path d="m8.5 14-2.5 3.5"/></svg>',
    },
    {
      id: 'cloud',
      label: '云主机',
      bg: 'rgba(99, 102, 241, 0.16)',
      fg: '#818cf8',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="M17.5 19H7a4.5 4.5 0 0 1-.4-9 6 6 0 0 1 11.7-1.4A4 4 0 0 1 17.5 19Z"/></svg>',
    },
    {
      id: 'router',
      label: '路由/网关',
      bg: 'rgba(20, 184, 166, 0.16)',
      fg: '#2dd4bf',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 13V7"/><path d="M17 13V7"/><path d="M4.5 5.5a10 10 0 0 1 5 0"/><path d="M14.5 5.5a10 10 0 0 1 5 0"/><circle cx="7" cy="16.5" r="0.8" fill="currentColor"/><circle cx="11" cy="16.5" r="0.8" fill="currentColor"/></svg>',
    },
    {
      id: 'database',
      label: '数据库',
      bg: 'rgba(168, 85, 247, 0.16)',
      fg: '#c084fc',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5"/><path d="M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/></svg>',
    },
    {
      id: 'bastion',
      label: '跳板机',
      bg: 'rgba(245, 158, 11, 0.16)',
      fg: '#f59e0b',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="M12 2 4 5v6c0 5.2 3.4 9.8 8 11 4.6-1.2 8-5.8 8-11V5l-8-3Z"/><path d="m9 12 2 2 4-4"/></svg>',
    },
    {
      id: 'windows',
      label: 'Windows',
      bg: 'rgba(14, 165, 233, 0.16)',
      fg: '#38bdf8',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="currentColor"><path d="M3 5.5 10.5 4.4v7.1H3V5.5Zm8.5-1.2L21 3v8.5h-9.5V4.3ZM3 12.5h7.5v7.1L3 18.5v-6Zm8.5 0H21V21l-9.5-1.3v-7.2Z"/></svg>',
    },
    {
      id: 'macos',
      label: 'macOS',
      bg: 'rgba(148, 163, 184, 0.22)',
      fg: '#94a3b8',
      svg: '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><rect x="3" y="4" width="18" height="13" rx="2"/><path d="M8 20h8"/><path d="m9 9 2.5 2-2.5 2"/><path d="M13 13h3"/></svg>',
    },
  ];
  const HOST_ICON_MAP = new Map(HOST_ICONS.map((x) => [x.id, x]));

  const state = {
    user: null,
    settings: { theme: 'dark', terminalTheme: 'tokyo-night', fontSize: 14, scrollback: 5000, monitorIntervalSec: 3, vaultLockEnabled: false },
    locked: false,
    hosts: [],
    credentials: [],
    snippets: [],
    sessions: new Map(),
    paneOrder: [],
    focusedSessionId: null,
    activeView: 'home', // 'home' | 'terminal'
    layout: '1x1',
    broadcastMode: false,
    broadcastTargets: new Set(),
    sftpPath: '~',
    editingFilePath: null,
    monitorTimer: null,
    renderedLayout: null,
    renderedPaneIds: [],
    desktop: false,
    storeEdition: false,
    pendingConnect: null,
    version: '',
    updateInfo: null,
    webUrl: '',
    webErr: '',
    wsBase: '',
    wsToken: '',
  };

  function openExternalURL(url) {
    if (!url) return;
    if (state.desktop && window.runtime && typeof window.runtime.BrowserOpenURL === 'function') {
      window.runtime.BrowserOpenURL(url);
      return;
    }
    window.open(url, '_blank', 'noopener');
  }

  function syncDesktopOpenTabBtn() {
    const btn = $('#btn-open-tab');
    if (!btn) return;
    if (!state.desktop) {
      btn.classList.remove('hidden');
      return;
    }
    if (state.webUrl) {
      btn.classList.remove('hidden');
      btn.title = t('titlebar.openBrowser', { url: state.webUrl });
    } else {
      btn.classList.add('hidden');
    }
  }

  const $ = (sel) => document.querySelector(sel);
  const $$ = (sel) => Array.from(document.querySelectorAll(sel));

  function apiUrl(path) {
    return new URL(path.replace(/^\/+/, ''), window.location.href).toString();
  }

  function wsUrl(path) {
    const clean = path.replace(/^\/+/, '');
    if (state.wsBase) {
      const u = new URL(clean, state.wsBase);
      if (state.wsToken) u.searchParams.set('token', state.wsToken);
      return u.toString();
    }
    const u = new URL(clean, window.location.href);
    u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:';
    return u.toString();
  }

  async function api(path, opts = {}) {
    const res = await fetch(apiUrl(path), {
      headers: opts.body instanceof FormData ? undefined : { 'Content-Type': 'application/json' },
      ...opts,
    });
    const text = await res.text();
    let data = {};
    try { data = text ? JSON.parse(text) : {}; } catch (_) {}
    if (!res.ok) {
      if (res.status === 423) {
        state.locked = true;
        renderLockOverlay();
      }
      throw new Error(data.error || t('common.requestFailed', { status: res.status }));
    }
    return data;
  }

  function toast(msg, type = 'info') {
    const el = document.createElement('div');
    el.className = `toast ${type === 'err' ? 'err' : type === 'ok' ? 'ok' : ''}`;
    el.textContent = msg;
    $('#toast-container').appendChild(el);
    setTimeout(() => el.remove(), 3500);
  }

  function escHtml(s) {
    return String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }

  function activeTermTheme() {
    return TERM_THEMES[state.settings.terminalTheme] || TERM_THEMES['tokyo-night'];
  }

  function applyLanguageUI() {
    I18N.applyDOM();
    syncDesktopOpenTabBtn();
    renderHosts();
    renderWelcomeCards();
    renderCredentials();
    renderSnippets();
    renderSessionTabs();
    state.sessions.forEach((s) => {
      const reconBtn = s.el && s.el.querySelector('[data-pact="reconnect"]');
      const closeBtn = s.el && s.el.querySelector('[data-pact="close"]');
      if (reconBtn) reconBtn.title = t('session.reconnectBtn');
      if (closeBtn) closeBtn.title = t('session.closeBtn');
    });
    const sftpBox = $('#sftp-dropzone');
    if (sftpBox && !state.focusedSessionId) {
      sftpBox.innerHTML = `<div class="empty-hint">${escHtml(t('sftp.noSession'))}</div>`;
    }
    syncStoreEditionUI();
    syncUpdateUI();
  }

  function syncStoreEditionUI() {
    if (!state.storeEdition) return;
    const quickPwd = $('#form-quick [name="password"]');
    if (quickPwd) {
      quickPwd.placeholder = t('modal.quick.passwordStorePlaceholder');
      quickPwd.required = true;
    }
    const quickSaveLbl = $('#quick-save-host-label');
    if (quickSaveLbl) {
      quickSaveLbl.textContent = t('modal.quick.saveHostStore');
    }
  }

  function syncUpdateUI() {
    const info = state.updateInfo;
    const badge = $('#btn-update-badge');
    const stEl = $('#settings-update-status');
    const verTitle = $('#settings-version-title');
    const curVer = state.version || ($('#app-version')?.textContent || '').replace(/^v/, '');
    if (verTitle) {
      verTitle.textContent = curVer ? `Ryo SSH v${curVer}` : 'Ryo SSH';
    }
    if (badge) {
      if (info && info.hasUpdate && info.latest) {
        badge.textContent = t('update.badge', { ver: info.latest });
        badge.title = t('update.availableTitle', { ver: info.latest });
        badge.classList.remove('hidden');
      } else {
        badge.classList.add('hidden');
      }
    }
    if (stEl) {
      stEl.style.cursor = '';
      stEl.onclick = null;
      if (!info) {
        stEl.textContent = curVer ? t('update.currentOnly', { ver: curVer }) : '';
      } else if (info.hasUpdate && info.latest) {
        stEl.textContent = t('update.availableStatus', { ver: info.latest });
        stEl.style.color = 'var(--accent)';
        stEl.style.cursor = 'pointer';
        stEl.onclick = () => openExternalURL(info.url);
      } else if (info.offline) {
        stEl.textContent = t('update.offline');
        stEl.style.color = '';
      } else {
        stEl.textContent = t('update.upToDate', { ver: info.current || curVer });
        stEl.style.color = '';
      }
    }
  }

  async function checkForUpdates(manual = false) {
    const stEl = $('#settings-update-status');
    if (manual && stEl) {
      stEl.textContent = t('update.checking');
      stEl.style.color = '';
    }
    try {
      const info = await api(manual ? 'api/version/check?force=1' : 'api/version/check');
      state.updateInfo = info;
      syncUpdateUI();
      if (info.hasUpdate && info.latest) {
        if (manual) {
          toast(t('update.toastAvailable', { ver: info.latest }), 'ok');
        } else {
          try {
            const seenKey = 'ryo_seen_ver_' + info.latest;
            if (!sessionStorage.getItem(seenKey)) {
              sessionStorage.setItem(seenKey, '1');
              toast(t('update.toastAvailable', { ver: info.latest }), 'ok');
            }
          } catch (_) {
            toast(t('update.toastAvailable', { ver: info.latest }), 'ok');
          }
        }
      } else if (manual) {
        if (info.offline) toast(t('update.offline'), 'err');
        else toast(t('update.upToDate', { ver: info.current || state.version }), 'ok');
      }
    } catch (_) {
      if (manual) toast(t('update.offline'), 'err');
    }
  }

  async function init() {
    I18N.applyDOM();
    bindUI();
    if (window.innerWidth <= 720) {
      $('#sidebar').classList.add('collapsed');
    }
    try {
      const me = await api('api/me');
      state.user = me.user;
      state.locked = me.locked;
      state.settings = { ...state.settings, ...me.settings };
      I18N.setLang(state.settings.language || 'auto');
      if (me.storeEdition) {
        state.storeEdition = true;
        state.locked = false;
        document.documentElement.setAttribute('data-store-edition', 'true');
      }
      if (me.desktop) {
        state.desktop = true;
        state.wsBase = me.wsBase || '';
        state.wsToken = me.wsToken || '';
        state.webUrl = me.webUrl || '';
        state.webErr = me.webErr || '';
        document.documentElement.setAttribute('data-desktop', 'true');
      }
      applyThemeAndSettings();
      applyLanguageUI();
      if (me.version) {
        state.version = me.version.replace(/^v/, '');
        const verEl = $('#app-version');
        if (verEl) verEl.textContent = 'v' + state.version;
      }
      $('#user-badge').textContent = 'ryo.hvncloud.com';
      renderLockOverlay();
      if (!state.locked) {
        await refreshVaultData();
        await restoreActiveSessions();
      }
      checkForUpdates(false);
    } catch (err) {
      toast(t('common.initFailed', { msg: err.message }), 'err');
    }
  }

  function applyThemeAndSettings() {
    document.documentElement.setAttribute('data-theme', state.settings.theme || 'dark');
    const tName = state.settings.terminalTheme || 'tokyo-night';
    const tTheme = activeTermTheme();
    document.documentElement.setAttribute('data-term-light', LIGHT_TERM_THEMES.has(tName) ? 'true' : 'false');
    document.documentElement.style.setProperty('--term-bg', tTheme.background);

    const lockBtn = $('#btn-vault-lock-state');
    if (state.settings.vaultLockEnabled) {
      lockBtn.classList.remove('hidden');
      $('#vault-lock-desc').textContent = t('modal.settings.vaultLockEnabled');
      $('#btn-toggle-vault-lock').textContent = t('modal.settings.vaultDisable');
    } else {
      lockBtn.classList.add('hidden');
      $('#vault-lock-desc').textContent = t('modal.settings.vaultLockDisabled');
      $('#btn-toggle-vault-lock').textContent = t('modal.settings.vaultEnable');
    }

    state.sessions.forEach((s) => {
      s.term.options.fontSize = state.settings.fontSize || 14;
      s.term.options.theme = { ...tTheme };
      s.term.refresh(0, s.term.rows - 1);
      s.fit.fit();
    });
    startMonitorLoop();
  }

  function renderLockOverlay() {
    $('#vault-unlock-overlay').classList.toggle('hidden', !state.locked);
  }

  async function refreshVaultData() {
    const [hRes, cRes, sRes] = await Promise.all([
      api('api/hosts'),
      state.storeEdition ? Promise.resolve({ credentials: [] }) : api('api/credentials'),
      api('api/snippets'),
    ]);
    state.hosts = hRes.hosts || [];
    state.credentials = cRes.credentials || [];
    state.snippets = sRes.snippets || [];
    renderHosts();
    renderCredentials();
    renderSnippets();
    renderWelcomeCards();
  }

  async function restoreActiveSessions() {
    try {
      const res = await api('api/sessions');
      const list = res.sessions || [];
      for (const info of list) {
        if (info.status === 'connected' && !state.sessions.has(info.id)) {
          attachSessionUI(info);
        }
      }
    } catch (_) {}
  }

  function hostAuthMeta(h) {
    let auth = { cls: '', icon: SVG.server, label: t('host.authPassword') };
    if (state.storeEdition) auth = { cls: 'ask', icon: SVG.lock, label: t('host.authStore') };
    else if (h.credentialId) auth = { cls: 'vault', icon: SVG.key, label: t('host.authVault') };
    else if (h.authType === 'key') auth = { cls: 'key', icon: SVG.key, label: t('host.authKey') };
    else if (h.authType === 'interactive') auth = { cls: 'ask', icon: SVG.lock, label: t('host.authInteractive') };

    if (h.icon && HOST_ICON_MAP.has(h.icon)) {
      const ico = HOST_ICON_MAP.get(h.icon);
      return { ...auth, icon: ico.svg, style: `background:${ico.bg};color:${ico.fg};` };
    }
    return { ...auth, style: '' };
  }

  function connectedSessionsForHost(hostID) {
    if (!hostID) return [];
    const list = [];
    for (const id of state.paneOrder) {
      const s = state.sessions.get(id);
      if (s && s.info.hostId === hostID && s.info.status === 'connected') {
        list.push(s);
      }
    }
    return list;
  }

  function focusOrConnectHost(h) {
    const live = connectedSessionsForHost(h.id);
    if (live.length > 0) {
      const cur = live.find((s) => s.info.id === state.focusedSessionId) || live[live.length - 1];
      state.activeView = 'terminal';
      focusSession(cur.info.id);
      renderWorkspace();
      if (window.innerWidth <= 720) {
        $('#sidebar').classList.add('collapsed');
      }
      return;
    }
    connectSavedHost(h);
  }

  function renderHosts() {
    const q = ($('#host-search').value || '').trim().toLowerCase();
    const list = state.hosts.filter((h) =>
      !q ||
      (h.name || '').toLowerCase().includes(q) ||
      (h.host || '').toLowerCase().includes(q) ||
      (h.group || '').toLowerCase().includes(q)
    );
    const container = $('#host-list');
    container.innerHTML = '';
    if (list.length === 0) {
      container.innerHTML = `<div class="empty-hint">${escHtml(t('host.emptySidebar'))}</div>`;
      return;
    }

    const groups = new Map();
    for (const h of list) {
      const g = h.favorite ? t('host.pinned') : (h.group || t('host.defaultGroup'));
      if (!groups.has(g)) groups.set(g, []);
      groups.get(g).push(h);
    }

    const focusedSess = state.sessions.get(state.focusedSessionId);

    groups.forEach((items, gName) => {
      const gh = document.createElement('div');
      gh.className = 'group-header';
      gh.textContent = `${gName} · ${items.length}`;
      container.appendChild(gh);

      for (const h of items) {
        const meta = hostAuthMeta(h);
        const live = connectedSessionsForHost(h.id);
        const isConnected = live.length > 0;
        const isActive = state.activeView === 'terminal' && focusedSess && focusedSess.info.hostId === h.id;
        const el = document.createElement('div');
        el.className = `host-item ${isConnected ? 'is-connected' : ''} ${isActive ? 'is-active' : ''}`;
        el.innerHTML = `
          <div class="avatar-badge ${meta.cls}" style="${meta.style}">
            ${meta.icon}
            ${isConnected ? '<span class="online-dot"></span>' : ''}
          </div>
          <div class="item-main">
            <div class="item-title">${escHtml(h.name)}</div>
            <div class="item-sub">${escHtml(h.username || 'root')}@${escHtml(h.host)}:${h.port}</div>
          </div>
          <div class="item-actions">
            ${live.length > 1 ? `<span class="host-sess-pill">${live.length}</span>` : ''}
            <button class="icon-btn xs" data-act="new-tab" title="${escHtml(t('host.newTabTitle'))}">${SVG.plus}</button>
            <button class="icon-btn xs" data-act="edit" title="${escHtml(t('common.edit'))}">${SVG.edit}</button>
            <button class="icon-btn xs" data-act="del" title="${escHtml(t('common.delete'))}">${SVG.trash}</button>
          </div>
        `;
        el.addEventListener('click', (e) => {
          const btn = e.target.closest('button');
          if (btn) {
            e.stopPropagation();
            if (btn.dataset.act === 'new-tab') connectSavedHost(h);
            if (btn.dataset.act === 'edit') openHostModal(h);
            if (btn.dataset.act === 'del') deleteHost(h);
            return;
          }
          focusOrConnectHost(h);
        });
        container.appendChild(el);
      }
    });
  }

  function renderWelcomeCards() {
    const wrap = $('#welcome-cards');
    wrap.innerHTML = '';
    $('#host-count-badge').textContent = `${state.hosts.length}`;
    const sorted = [...state.hosts].sort((a, b) => (b.favorite ? 1 : 0) - (a.favorite ? 1 : 0));
    if (sorted.length === 0) {
      wrap.innerHTML = `<div class="empty-hint" style="grid-column:1/-1">${escHtml(t('host.emptyWelcome'))}</div>`;
      return;
    }
    for (const h of sorted) {
      const meta = hostAuthMeta(h);
      const live = connectedSessionsForHost(h.id);
      const card = document.createElement('div');
      card.className = 'w-card';
      card.innerHTML = `
        <div class="w-card-top">
          <div style="display:flex;align-items:center;gap:9px;min-width:0;">
            <div class="avatar-badge ${meta.cls}" style="${meta.style}">
              ${meta.icon}
              ${live.length > 0 ? '<span class="online-dot"></span>' : ''}
            </div>
            <div class="w-card-title">${escHtml(h.name)}</div>
          </div>
          <div style="display:flex;align-items:center;gap:4px;">
            <button class="icon-btn xs" data-act="new-tab" title="${escHtml(t('host.newTabTitle'))}">${SVG.plus}</button>
            <span class="tag-pill">${escHtml(meta.label)}</span>
          </div>
        </div>
        <div class="w-card-sub">${escHtml(h.username || 'root')}@${escHtml(h.host)}:${h.port}</div>
        <div class="w-card-foot">
          <span>${escHtml(h.favorite ? t('host.pinned') : (h.group || t('host.defaultGroup')))}</span>
          <span>${live.length > 0 ? t('host.connectedCount', { count: live.length }) : (h.jumpHostId ? t('host.jumpBadge') : t('host.directBadge'))}</span>
        </div>
      `;
      card.addEventListener('click', (e) => {
        const btn = e.target.closest('button');
        if (btn && btn.dataset.act === 'new-tab') {
          e.stopPropagation();
          connectSavedHost(h);
          return;
        }
        focusOrConnectHost(h);
      });
      wrap.appendChild(card);
    }
  }

  function renderCredentials() {
    const container = $('#cred-list');
    container.innerHTML = '';
    if (state.credentials.length === 0) {
      container.innerHTML = `<div class="empty-hint">${escHtml(t('cred.empty'))}</div>`;
      return;
    }
    for (const c of state.credentials) {
      const isKey = c.authType === 'key';
      const el = document.createElement('div');
      el.className = 'cred-item';
      el.innerHTML = `
        <div class="avatar-badge ${isKey ? 'key' : ''}">${isKey ? SVG.key : SVG.lock}</div>
        <div class="item-main">
          <div class="item-title">${escHtml(c.name)}</div>
          <div class="item-sub">${escHtml(c.username || '-')} · ${escHtml(isKey ? t('cred.typeKey') : t('cred.typePass'))}</div>
        </div>
        <div class="item-actions">
          <button class="icon-btn xs" data-act="edit" title="${escHtml(t('common.edit'))}">${SVG.edit}</button>
          <button class="icon-btn xs" data-act="del" title="${escHtml(t('common.delete'))}">${SVG.trash}</button>
        </div>
      `;
      el.addEventListener('click', (e) => {
        const btn = e.target.closest('button');
        if (!btn) return;
        if (btn.dataset.act === 'edit') openCredModal(c);
        if (btn.dataset.act === 'del') deleteCredential(c);
      });
      container.appendChild(el);
    }
  }

  function renderSnippets() {
    const container = $('#snippet-list');
    container.innerHTML = '';
    const groups = new Map();
    for (const sn of state.snippets) {
      const cat = sn.category || t('snippets.defaultCat');
      if (!groups.has(cat)) groups.set(cat, []);
      groups.get(cat).push(sn);
    }
    groups.forEach((items, cat) => {
      const gh = document.createElement('div');
      gh.className = 'group-header';
      gh.textContent = cat;
      container.appendChild(gh);
      for (const sn of items) {
        const el = document.createElement('div');
        el.className = 'snippet-item';
        el.innerHTML = `
          <div class="avatar-badge">${SVG.zap}</div>
          <div class="item-main">
            <div class="item-title">${escHtml(sn.name)}</div>
            <div class="item-sub">${escHtml(sn.command)}</div>
          </div>
          <div class="item-actions">
            <button class="icon-btn xs" data-act="edit" title="${escHtml(t('common.edit'))}">${SVG.edit}</button>
            <button class="icon-btn xs" data-act="del" title="${escHtml(t('common.delete'))}">${SVG.trash}</button>
          </div>
        `;
        el.addEventListener('click', (e) => {
          const btn = e.target.closest('button');
          if (btn) {
            e.stopPropagation();
            if (btn.dataset.act === 'edit') openSnippetModal(sn);
            if (btn.dataset.act === 'del') deleteSnippet(sn);
            return;
          }
          runSnippet(sn);
        });
        container.appendChild(el);
      }
    });
  }

  function promptConnectPassword(target, onSubmit) {
    state.pendingConnect = onSubmit;
    $('#connect-pass-hint').textContent = t('modal.connectPass.hint', { target });
    const inp = $('#connect-pass-input');
    inp.value = '';
    openModal('#modal-connect-pass');
    setTimeout(() => inp.focus(), 40);
  }

  async function connectSavedHost(h) {
    if (state.storeEdition || (h.authType === 'interactive' && !h.credentialId)) {
      const target = `${h.username || 'root'}@${h.host}:${h.port || 22}`;
      promptConnectPassword(target, (runtimeSecret) => openSession({ hostId: h.id, runtimeSecret }));
      return;
    }
    await openSession({ hostId: h.id, runtimeSecret: '' });
  }

  async function openSession(payload) {
    try {
      toast(t('session.connecting'));
      const info = await api('api/sessions', {
        method: 'POST',
        body: JSON.stringify({ ...payload, cols: 120, rows: 32 }),
      });
      const safePayload = state.storeEdition
        ? (payload.quickHost ? { quickHost: { host: payload.quickHost.host, port: payload.quickHost.port, username: payload.quickHost.username, authType: 'interactive' } } : { hostId: payload.hostId })
        : payload;
      attachSessionUI(info, safePayload);
      toast(t('session.connected', { name: info.hostName }), 'ok');
      if (window.innerWidth <= 720) {
        $('#sidebar').classList.add('collapsed');
      }
    } catch (err) {
      toast(err.message, 'err');
    }
  }

  async function reconnectSession(sessObj) {
    if (sessObj.info.status === 'connected') {
      connectTerminalWS(sessObj, true);
      return;
    }
    if (state.storeEdition) {
      const target = `${sessObj.info.username}@${sessObj.info.addr}`;
      promptConnectPassword(target, async (runtimeSecret) => {
        let payload = null;
        if (sessObj.info.hostId) {
          payload = { hostId: sessObj.info.hostId, runtimeSecret };
        } else if (sessObj.connectPayload && sessObj.connectPayload.quickHost) {
          const q = sessObj.connectPayload.quickHost;
          payload = {
            quickHost: { host: q.host, port: q.port, username: q.username, authType: 'interactive' },
            runtimeSecret,
          };
        }
        if (!payload) {
          toast(t('session.ephemeralNoReconnect'), 'err');
          return;
        }
        await performReconnect(sessObj, payload);
      });
      return;
    }
    const payload = sessObj.info.hostId
      ? { hostId: sessObj.info.hostId }
      : (sessObj.connectPayload || null);
    if (!payload) {
      toast(t('session.ephemeralNoReconnect'), 'err');
      return;
    }
    await performReconnect(sessObj, payload);
  }

  async function performReconnect(sessObj, payload) {
    try {
      sessObj.term.write(`\r\n\x1b[90m${t('session.reconnecting')}\x1b[0m\r\n`);
      const newInfo = await api('api/sessions', {
        method: 'POST',
        body: JSON.stringify({ ...payload, cols: sessObj.term.cols || 120, rows: sessObj.term.rows || 32 }),
      });
      const oldId = sessObj.info.id;
      if (sessObj.ws) sessObj.ws.close();
      state.sessions.delete(oldId);
      state.sessions.set(newInfo.id, sessObj);
      sessObj.info = newInfo;
      sessObj.el.dataset.sessionId = newInfo.id;
      state.paneOrder = state.paneOrder.map((x) => (x === oldId ? newInfo.id : x));
      state.renderedPaneIds = state.renderedPaneIds.map((x) => (x === oldId ? newInfo.id : x));
      if (state.broadcastTargets.has(oldId)) {
        state.broadcastTargets.delete(oldId);
        state.broadcastTargets.add(newInfo.id);
      }
      if (state.focusedSessionId === oldId) {
        state.focusedSessionId = newInfo.id;
      }
      connectTerminalWS(sessObj, true);
      renderHosts();
      renderWelcomeCards();
    } catch (err) {
      toast(t('session.reconnectFailed', { msg: err.message }), 'err');
    }
  }

  function attachSessionUI(info, connectPayload = null) {
    const paneEl = document.createElement('div');
    paneEl.className = 'term-pane';
    paneEl.dataset.sessionId = info.id;
    paneEl.innerHTML = `
      <div class="pane-head">
        <span>${escHtml(info.hostName)} · ${escHtml(info.username)}@${escHtml(info.addr)}</span>
        <div style="display:flex;gap:2px;">
          <button class="icon-btn xs" data-pact="reconnect" title="${escHtml(t('session.reconnectBtn'))}">${SVG.refresh}</button>
          <button class="icon-btn xs" data-pact="close" title="${escHtml(t('session.closeBtn'))}">✕</button>
        </div>
      </div>
      <div class="pane-body"></div>
    `;
    const bodyEl = paneEl.querySelector('.pane-body');

    const term = new window.Terminal({
      cursorBlink: true,
      scrollback: state.settings.scrollback || 5000,
      fontSize: state.settings.fontSize || 14,
      fontFamily: state.settings.fontFamily || "'JetBrains Mono', 'Fira Code', Menlo, Consolas, monospace",
      theme: activeTermTheme(),
      allowProposedApi: true,
    });
    const fitAddon = new window.FitAddon.FitAddon();
    const searchAddon = new window.SearchAddon.SearchAddon();
    const webLinksAddon = new window.WebLinksAddon.WebLinksAddon();
    term.loadAddon(fitAddon);
    term.loadAddon(searchAddon);
    term.loadAddon(webLinksAddon);
    term.open(bodyEl);

    const sessObj = {
      info,
      connectPayload,
      term,
      fit: fitAddon,
      search: searchAddon,
      ws: null,
      el: paneEl,
      bodyEl,
      modCtrl: false,
      modAlt: false,
    };

    state.sessions.set(info.id, sessObj);
    state.paneOrder.push(info.id);
    state.broadcastTargets.add(info.id);

    paneEl.addEventListener('mousedown', () => focusSession(info.id));
    paneEl.querySelector('[data-pact="close"]').addEventListener('click', (e) => {
      e.stopPropagation();
      closeSession(info.id);
    });
    paneEl.querySelector('[data-pact="reconnect"]').addEventListener('click', (e) => {
      e.stopPropagation();
      reconnectSession(sessObj);
    });

    term.onData((data) => {
      sendTerminalInput(sessObj, applyMobileModifiers(sessObj, data));
    });
    term.onResize(({ cols, rows }) => {
      if (sessObj.ws && sessObj.ws.readyState === WebSocket.OPEN) {
        sessObj.ws.send(JSON.stringify({ type: 'resize', cols, rows }));
      }
    });

    state.activeView = 'terminal';
    connectTerminalWS(sessObj, false);
    focusSession(info.id);
    renderWorkspace();
  }

  function connectTerminalWS(sessObj, manual) {
    if (sessObj.ws && (sessObj.ws.readyState === WebSocket.OPEN || sessObj.ws.readyState === WebSocket.CONNECTING)) {
      sessObj.ws.close();
    }
    const ws = new WebSocket(wsUrl(`ws/terminal/${sessObj.info.id}`));
    ws.binaryType = 'arraybuffer';
    sessObj.ws = ws;

    ws.onopen = () => {
      sessObj.info.status = 'connected';
      sessObj.fit.fit();
      ws.send(JSON.stringify({ type: 'resize', cols: sessObj.term.cols, rows: sessObj.term.rows }));
      renderSessionTabs();
      renderHosts();
      renderWelcomeCards();
      if (manual) toast(t('session.reconnected'), 'ok');
    };
    ws.onmessage = (ev) => {
      if (ev.data instanceof ArrayBuffer) {
        sessObj.term.write(new Uint8Array(ev.data));
        return;
      }
      try {
        const msg = JSON.parse(ev.data);
        if (msg.type === 'status' && msg.status === 'closed') {
          sessObj.info.status = 'closed';
          sessObj.term.write(`\r\n\x1b[33m${t('session.closedNotice')}\x1b[0m\r\n`);
          renderSessionTabs();
          renderHosts();
          renderWelcomeCards();
        }
      } catch (_) {}
    };
    ws.onclose = () => {
      if (state.sessions.has(sessObj.info.id) && sessObj.info.status === 'connected') {
        sessObj.term.write(`\r\n\x1b[90m${t('session.disconnectedNotice')}\x1b[0m\r\n`);
      }
    };
  }

  function sendTerminalInput(sessObj, data) {
    if (state.broadcastMode && state.broadcastTargets.size > 0) {
      const targets = Array.from(state.broadcastTargets);
      api('api/sessions/broadcast', {
        method: 'POST',
        body: JSON.stringify({ sessionIds: targets, data }),
      }).catch(() => {});
      return;
    }
    if (sessObj.ws && sessObj.ws.readyState === WebSocket.OPEN) {
      sessObj.ws.send(JSON.stringify({ type: 'input', data }));
    }
  }

  function applyMobileModifiers(sessObj, data) {
    if (!sessObj.modCtrl && !sessObj.modAlt) return data;
    let out = data;
    if (sessObj.modCtrl && data.length === 1) {
      const code = data.toUpperCase().charCodeAt(0);
      if (code >= 64 && code <= 95) out = String.fromCharCode(code - 64);
      sessObj.modCtrl = false;
      $('#vkey-ctrl').classList.remove('active');
    }
    if (sessObj.modAlt) {
      out = '\x1b' + out;
      sessObj.modAlt = false;
      $('#vkey-alt').classList.remove('active');
    }
    return out;
  }

  async function closeSession(id) {
    const s = state.sessions.get(id);
    if (!s) return;
    if (s.ws) s.ws.close();
    s.term.dispose();
    state.sessions.delete(id);
    state.broadcastTargets.delete(id);
    state.paneOrder = state.paneOrder.filter((x) => x !== id);
    api(`api/sessions/${id}`, { method: 'DELETE' }).catch(() => {});
    if (state.focusedSessionId === id) {
      state.focusedSessionId = state.paneOrder[0] || null;
    }
    if (state.paneOrder.length === 0) {
      state.activeView = 'home';
    }
    renderWorkspace();
    renderHosts();
    renderWelcomeCards();
  }

  function focusSession(id) {
    const changed = state.focusedSessionId !== id;
    state.focusedSessionId = id;
    if (changed) {
      state.sftpPath = '~';
      resetMonitorBar();
    }
    state.sessions.forEach((s, sid) => {
      s.el.classList.toggle('focused', sid === id);
    });
    const cur = state.sessions.get(id);
    if (cur && state.activeView === 'terminal') {
      cur.term.focus();
      if (!$('#right-drawer').classList.contains('hidden') && $('#drawer-sftp').classList.contains('active')) {
        loadSFTP('~');
      }
      fetchMetricsNow();
    }
    renderSessionTabs();
    renderHosts();
  }

  let draggingTabId = null;

  function clearTabDragMarkers() {
    $$('#tabs-container .tab-pill').forEach((el) => {
      el.classList.remove('dragging', 'drag-over-before', 'drag-over-after');
    });
  }

  function reorderSessionTab(dragId, targetId, insertAfter) {
    if (!dragId || !targetId || dragId === targetId) return;
    const fromIdx = state.paneOrder.indexOf(dragId);
    const toIdx = state.paneOrder.indexOf(targetId);
    if (fromIdx < 0 || toIdx < 0) return;
    const nextOrder = state.paneOrder.filter((x) => x !== dragId);
    const anchorIdx = nextOrder.indexOf(targetId);
    const insertIdx = insertAfter ? anchorIdx + 1 : anchorIdx;
    nextOrder.splice(insertIdx, 0, dragId);
    if (nextOrder.every((id, i) => id === state.paneOrder[i])) return;
    state.paneOrder = nextOrder;
    state.renderedPaneIds = [];
    renderWorkspace();
  }

  function renderSessionTabs() {
    $('#btn-home-tab').classList.toggle('active', state.activeView === 'home');
    const wrap = $('#tabs-container');
    wrap.innerHTML = '';
    if (!wrap.dataset.dndBound) {
      wrap.dataset.dndBound = '1';
      wrap.addEventListener('dragover', (e) => {
        if (!draggingTabId) return;
        if (e.target === wrap) {
          e.preventDefault();
          if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
          clearTabDragMarkers();
          const last = wrap.lastElementChild;
          if (last && last.dataset.sessionId !== draggingTabId) {
            last.classList.add('drag-over-after');
          }
        }
      });
      wrap.addEventListener('drop', (e) => {
        if (e.target !== wrap) return;
        e.preventDefault();
        const srcId = draggingTabId || (e.dataTransfer && e.dataTransfer.getData('text/plain'));
        const lastId = state.paneOrder[state.paneOrder.length - 1];
        draggingTabId = null;
        clearTabDragMarkers();
        if (srcId && lastId && srcId !== lastId) {
          reorderSessionTab(srcId, lastId, true);
        }
      });
    }
    state.paneOrder.forEach((id) => {
      const s = state.sessions.get(id);
      if (!s) return;
      const isAct = state.activeView === 'terminal' && id === state.focusedSessionId;
      const tab = document.createElement('div');
      tab.className = `tab-pill ${isAct ? 'active' : ''} ${s.info.status === 'closed' ? 'closed' : ''}`;
      tab.draggable = true;
      tab.dataset.sessionId = id;
      const chk = state.broadcastMode
        ? `<input type="checkbox" class="bc-chk" ${state.broadcastTargets.has(id) ? 'checked' : ''} />`
        : '';
      tab.innerHTML = `
        ${chk}
        <span class="status-dot"></span>
        <span class="tab-name">${escHtml(s.info.hostName)}</span>
        <button class="tab-close" title="${escHtml(t('session.tabClose'))}">✕</button>
      `;
      tab.addEventListener('dragstart', (e) => {
        if (e.target && e.target.closest && e.target.closest('.tab-close, .bc-chk')) {
          e.preventDefault();
          return;
        }
        draggingTabId = id;
        if (e.dataTransfer) {
          e.dataTransfer.effectAllowed = 'move';
          e.dataTransfer.setData('text/plain', id);
        }
        requestAnimationFrame(() => tab.classList.add('dragging'));
      });
      tab.addEventListener('dragover', (e) => {
        if (!draggingTabId || draggingTabId === id) return;
        e.preventDefault();
        if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
        const rect = tab.getBoundingClientRect();
        const after = e.clientX >= rect.left + rect.width / 2;
        clearTabDragMarkers();
        for (const el of wrap.children) {
          if (el.dataset.sessionId === draggingTabId) el.classList.add('dragging');
        }
        tab.classList.add(after ? 'drag-over-after' : 'drag-over-before');
      });
      tab.addEventListener('dragleave', (e) => {
        if (!tab.contains(e.relatedTarget)) {
          tab.classList.remove('drag-over-before', 'drag-over-after');
        }
      });
      tab.addEventListener('drop', (e) => {
        e.preventDefault();
        const srcId = draggingTabId || (e.dataTransfer && e.dataTransfer.getData('text/plain'));
        const rect = tab.getBoundingClientRect();
        const after = e.clientX >= rect.left + rect.width / 2;
        draggingTabId = null;
        clearTabDragMarkers();
        reorderSessionTab(srcId, id, after);
      });
      tab.addEventListener('dragend', () => {
        draggingTabId = null;
        clearTabDragMarkers();
      });
      tab.addEventListener('click', (e) => {
        if (e.target.classList.contains('bc-chk')) {
          if (e.target.checked) state.broadcastTargets.add(id);
          else state.broadcastTargets.delete(id);
          return;
        }
        if (e.target.classList.contains('tab-close')) {
          e.stopPropagation();
          closeSession(id);
          return;
        }
        state.activeView = 'terminal';
        focusSession(id);
        renderWorkspace();
      });
      wrap.appendChild(tab);
    });
  }

  function renderWorkspace() {
    const hasAny = state.paneOrder.length > 0;
    const showTerm = hasAny && state.activeView === 'terminal';

    $('#welcome-view').classList.toggle('hidden', showTerm);
    $('#pane-grid').classList.toggle('hidden', !showTerm);
    $('#monitor-bar').classList.toggle('hidden', !showTerm || !$('#btn-toggle-monitor').classList.contains('active'));

    const grid = $('#pane-grid');
    grid.className = `pane-grid layout-${state.layout}` + (showTerm ? '' : ' hidden');

    if (!showTerm) {
      state.renderedPaneIds = [];
      grid.innerHTML = '';
      renderSessionTabs();
      return;
    }

    const maxPanes = state.layout === '1x1' ? 1 : (state.layout === '2x2' ? 4 : 2);
    let visibleIds = [];
    if (maxPanes === 1) {
      const f = state.focusedSessionId && state.sessions.has(state.focusedSessionId) ? state.focusedSessionId : state.paneOrder[0];
      visibleIds = [f];
    } else {
      // Keep currently visible panes when switching focus among already-visible panes
      const prevValid = state.renderedPaneIds.filter((id) => state.sessions.has(id));
      visibleIds = prevValid.slice(0, maxPanes);
      for (const id of state.paneOrder) {
        if (visibleIds.length >= maxPanes) break;
        if (!visibleIds.includes(id)) visibleIds.push(id);
      }
      if (state.focusedSessionId && state.sessions.has(state.focusedSessionId) && !visibleIds.includes(state.focusedSessionId)) {
        if (visibleIds.length < maxPanes) {
          visibleIds.push(state.focusedSessionId);
        } else {
          visibleIds[visibleIds.length - 1] = state.focusedSessionId;
        }
      }
    }

    const sameLayout = state.renderedLayout === state.layout &&
      visibleIds.length === state.renderedPaneIds.length &&
      visibleIds.every((id, i) => id === state.renderedPaneIds[i]);

    if (!sameLayout) {
      grid.innerHTML = '';
      for (const id of visibleIds) {
        const s = state.sessions.get(id);
        if (s) grid.appendChild(s.el);
      }
      state.renderedLayout = state.layout;
      state.renderedPaneIds = visibleIds;
    }

    requestAnimationFrame(() => {
      for (const id of visibleIds) {
        const s = state.sessions.get(id);
        if (s) s.fit.fit();
      }
      const focused = state.sessions.get(state.focusedSessionId);
      if (focused) focused.term.focus();
    });
    renderSessionTabs();
  }

  function startMonitorLoop() {
    if (state.monitorTimer) clearInterval(state.monitorTimer);
    const sec = Number(state.settings.monitorIntervalSec ?? 3);
    if (sec <= 0) return;
    state.monitorTimer = setInterval(fetchMetricsNow, sec * 1000);
  }

  function resetMonitorBar() {
    $('#m-host').textContent = '-';
    $('#m-lat').textContent = '-';
    $('#m-cpu-chip').classList.remove('hidden');
    $('#m-cpu').textContent = '-';
    $('#m-cpu-bar').style.width = '0%';
    $('#m-mem-chip').classList.remove('hidden');
    $('#m-mem').textContent = '-';
    $('#m-mem-bar').style.width = '0%';
    $('#m-swap-chip').classList.add('hidden');
    $('#m-gpu-chip').classList.add('hidden');
    $('#m-temp-chip').classList.add('hidden');
    $('#m-disk-chip').classList.add('hidden');
    $('#m-net-chip').classList.add('hidden');
    $('#m-load-chip').classList.add('hidden');
    $('#m-up-chip').classList.add('hidden');
  }

  function fmtUptime(sec) {
    const s = Number(sec) || 0;
    if (s <= 0) return '';
    const d = Math.floor(s / 86400);
    const h = Math.floor((s % 86400) / 3600);
    const m = Math.floor((s % 3600) / 60);
    if (d > 0) return `${d}d ${h}h`;
    if (h > 0) return `${h}h ${m}m`;
    return `${Math.max(1, m)}m`;
  }

  function fmtMemMB(mb) {
    if (!mb) return '0M';
    if (mb >= 1024) return (mb / 1024).toFixed(1) + 'G';
    return mb + 'M';
  }

  async function fetchMetricsNow() {
    if (state.activeView !== 'terminal' || !$('#btn-toggle-monitor').classList.contains('active')) return;
    const id = state.focusedSessionId;
    if (!id) return;
    const s = state.sessions.get(id);
    if (!s || s.info.status !== 'connected') return;
    try {
      const m = await api(`api/sessions/${id}/metrics`);
      $('#m-host').textContent = m.hostname || s.info.hostName;

      const hasCPU = !!m.hasCpu;
      $('#m-cpu-chip').classList.toggle('hidden', !hasCPU);
      if (hasCPU) {
        $('#m-cpu').textContent = `${m.cpuPercent.toFixed(1)}%`;
        $('#m-cpu-bar').style.width = `${Math.min(100, Math.max(2, m.cpuPercent)).toFixed(0)}%`;
      }

      const hasMem = Number(m.memTotalKB) > 0;
      $('#m-mem-chip').classList.toggle('hidden', !hasMem);
      if (hasMem) {
        $('#m-mem').textContent = `${fmtKB(m.memUsedKB)}/${fmtKB(m.memTotalKB)}`;
        $('#m-mem-bar').style.width = `${Math.min(100, Math.max(2, m.memPercent)).toFixed(0)}%`;
      }

      const hasSwap = Number(m.swapTotalKB) > 0;
      $('#m-swap-chip').classList.toggle('hidden', !hasSwap);
      if (hasSwap) {
        $('#m-swap').textContent = `${fmtKB(m.swapUsedKB)}/${fmtKB(m.swapTotalKB)}`;
      }

      const g = m.gpu;
      const hasGPU = !!(g && (typeof g.utilPercent === 'number' || Number(g.memTotalMB) > 0 || g.name));
      $('#m-gpu-chip').classList.toggle('hidden', !hasGPU);
      if (hasGPU) {
        const parts = [];
        const hasUtil = typeof g.utilPercent === 'number' && !Number.isNaN(g.utilPercent);
        $('#m-gpu-bar-wrap').classList.toggle('hidden', !hasUtil);
        if (hasUtil) {
          parts.push(`${g.utilPercent.toFixed(0)}%`);
          $('#m-gpu-bar').style.width = `${Math.min(100, Math.max(2, g.utilPercent)).toFixed(0)}%`;
        }
        if (Number(g.memTotalMB) > 0) {
          parts.push(`${fmtMemMB(g.memUsedMB || 0)}/${fmtMemMB(g.memTotalMB)}`);
        }
        if (typeof g.tempC === 'number' && !Number.isNaN(g.tempC)) {
          parts.push(`${g.tempC.toFixed(0)}°C`);
        }
        $('#m-gpu').textContent = parts.join(' · ') || g.name || '-';
        $('#m-gpu-chip').title = g.name || 'GPU';
      }

      const hasTemp = typeof m.tempC === 'number' && !Number.isNaN(m.tempC);
      $('#m-temp-chip').classList.toggle('hidden', !hasTemp);
      if (hasTemp) {
        $('#m-temp').textContent = `${m.tempC.toFixed(1)}°C`;
        $('#m-temp-chip').title = m.tempSource ? t('monitor.tempSourceTitle', { src: m.tempSource }) : '';
      }

      const hasDisk = !!m.diskTotal;
      $('#m-disk-chip').classList.toggle('hidden', !hasDisk);
      if (hasDisk) {
        $('#m-disk').textContent = `${m.diskUsed}/${m.diskTotal} (${m.diskPct})`;
      }

      const hasNet = !!m.hasNet;
      $('#m-net-chip').classList.toggle('hidden', !hasNet);
      if (hasNet) {
        $('#m-net').textContent = `↓${fmtBytes(m.netRxBps)}/s ↑${fmtBytes(m.netTxBps)}/s`;
      }

      const hasLoad = !!m.loadAvg;
      $('#m-load-chip').classList.toggle('hidden', !hasLoad);
      if (hasLoad) {
        $('#m-load').textContent = m.loadAvg;
      }

      const hasUp = Number(m.uptimeSec) > 0;
      $('#m-up-chip').classList.toggle('hidden', !hasUp);
      if (hasUp) {
        $('#m-up').textContent = fmtUptime(m.uptimeSec);
      }

      $('#m-lat').textContent = `${m.latencyMs} ms`;
    } catch (_) {}
  }

  function fmtKB(kb) {
    if (!kb) return '0M';
    if (kb > 1024 * 1024) return (kb / 1024 / 1024).toFixed(1) + 'G';
    return Math.round(kb / 1024) + 'M';
  }

  function fmtBytes(b) {
    if (!b) return '0B';
    if (b < 1024) return b + 'B';
    if (b < 1024 * 1024) return (b / 1024).toFixed(1) + 'K';
    return (b / 1024 / 1024).toFixed(1) + 'M';
  }

  async function loadSFTP(targetPath) {
    const id = state.focusedSessionId;
    const box = $('#sftp-dropzone');
    if (!id) {
      box.innerHTML = `<div class="empty-hint">${escHtml(t('sftp.noSession'))}</div>`;
      return;
    }
    try {
      const res = await api(`api/sftp/${id}/ls?path=${encodeURIComponent(targetPath || state.sftpPath || '~')}`);
      state.sftpPath = res.path;
      $('#sftp-path').value = res.path;
      const entries = res.entries || [];
      box.innerHTML = '';
      if (entries.length === 0) {
        box.innerHTML = `<div class="empty-hint">${escHtml(t('sftp.emptyDir'))}</div>`;
        return;
      }
      for (const e of entries) {
        const row = document.createElement('div');
        row.className = 'sftp-row';
        row.innerHTML = `
          <span class="sftp-ico ${e.isDir ? 'dir' : ''}">${e.isDir ? SVG.folder : SVG.file}</span>
          <span class="sftp-name" title="${escHtml(e.path)}">${escHtml(e.name)}</span>
          <span class="sftp-meta">${e.isDir ? '' : fmtBytes(e.size)}</span>
          <div class="item-actions">
            ${e.isDir ? '' : `<button class="icon-btn xs" data-sact="edit" title="${escHtml(t('sftp.edit'))}">${SVG.edit}</button>`}
            ${e.isDir ? '' : `<button class="icon-btn xs" data-sact="dl" title="${escHtml(t('sftp.download'))}">${SVG.download}</button>`}
            <button class="icon-btn xs" data-sact="mv" title="${escHtml(t('sftp.rename'))}">${SVG.rename}</button>
            <button class="icon-btn xs" data-sact="rm" title="${escHtml(t('sftp.delete'))}">${SVG.trash}</button>
          </div>
        `;
        row.addEventListener('click', async (ev) => {
          const btn = ev.target.closest('button');
          if (!btn) {
            if (e.isDir) loadSFTP(e.path);
            return;
          }
          ev.stopPropagation();
          const act = btn.dataset.sact;
          try {
            if (act === 'dl') {
              const a = document.createElement('a');
              a.href = apiUrl(`api/sftp/${id}/download?path=${encodeURIComponent(e.path)}`);
              a.download = e.name || '';
              document.body.appendChild(a);
              a.click();
              a.remove();
            } else if (act === 'edit') {
              openRemoteEditor(id, e.path);
            } else if (act === 'mv') {
              const np = window.prompt(t('sftp.renamePrompt'), e.path);
              if (np && np !== e.path) {
                await api(`api/sftp/${id}/rename`, { method: 'POST', body: JSON.stringify({ oldPath: e.path, newPath: np }) });
                loadSFTP(state.sftpPath);
              }
            } else if (act === 'rm') {
              if (!window.confirm(t('sftp.confirmDelete', { name: e.name }))) return;
              await api(`api/sftp/${id}/rm`, { method: 'POST', body: JSON.stringify({ path: e.path, recursive: e.isDir }) });
              loadSFTP(state.sftpPath);
            }
          } catch (err) {
            toast(err.message, 'err');
          }
        });
        box.appendChild(row);
      }
    } catch (err) {
      toast(t('sftp.readFailed', { msg: err.message }), 'err');
    }
  }

  async function openRemoteEditor(sessionId, filePath) {
    try {
      const res = await api(`api/sftp/${sessionId}/file?path=${encodeURIComponent(filePath)}`);
      state.editingFilePath = filePath;
      $('#editor-filename').textContent = t('modal.editor.editing', { path: filePath });
      $('#editor-textarea').value = res.content || '';
      openModal('#modal-editor');
    } catch (err) {
      toast(err.message, 'err');
    }
  }

  async function uploadFilesToSFTP(files) {
    const id = state.focusedSessionId;
    if (!id || !files.length) return;
    const fd = new FormData();
    fd.append('dir', state.sftpPath || '~');
    for (const f of files) fd.append('file', f);
    try {
      toast(t('sftp.uploading', { count: files.length }));
      await api(`api/sftp/${id}/upload?dir=${encodeURIComponent(state.sftpPath || '~')}`, { method: 'POST', body: fd });
      toast(t('sftp.uploadDone'), 'ok');
      loadSFTP(state.sftpPath);
    } catch (err) {
      toast(t('sftp.uploadFailed', { msg: err.message }), 'err');
    }
  }

  function runSnippet(sn) {
    const s = state.sessions.get(state.focusedSessionId);
    if (!s) {
      toast(t('snippets.selectSessionFirst'), 'err');
      return;
    }
    let cmd = sn.command;
    const vars = Array.from(new Set([...cmd.matchAll(/\{\{([^}]+)\}\}/g)].map((m) => m[1].trim())));
    for (const v of vars) {
      const val = window.prompt(t('snippets.paramPrompt', { name: v }));
      if (val === null) return;
      cmd = cmd.replaceAll(`{{${v}}}`, val);
    }
    if (sn.autoExecute) cmd += '\n';
    state.activeView = 'terminal';
    renderWorkspace();
    sendTerminalInput(s, cmd);
    s.term.focus();
  }

  function openModal(sel) {
    $('#modal-backdrop').classList.remove('hidden');
    $(sel).classList.remove('hidden');
  }

  function closeAllModals() {
    $('#modal-backdrop').classList.add('hidden');
    $$('.modal').forEach((m) => m.classList.add('hidden'));
  }

  function renderIconPicker(selectedId) {
    const wrap = $('#host-icon-picker');
    const f = $('#form-host');
    f.icon.value = selectedId || '';
    wrap.innerHTML = '';
    for (const ico of HOST_ICONS) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = `icon-opt ${(selectedId || '') === ico.id ? 'active' : ''}`;
      const icoLabel = ['auto', 'fnos', 'cloud', 'router', 'database', 'bastion'].includes(ico.id) ? t('icon.' + ico.id) : ico.label;
      btn.innerHTML = `
        <span class="icon-opt-badge" style="background:${ico.bg};color:${ico.fg};">${ico.svg}</span>
        <span>${escHtml(icoLabel)}</span>
      `;
      btn.addEventListener('click', () => {
        f.icon.value = ico.id;
        wrap.querySelectorAll('.icon-opt').forEach((x) => x.classList.remove('active'));
        btn.classList.add('active');
      });
      wrap.appendChild(btn);
    }
  }

  function openHostModal(h = null) {
    const f = $('#form-host');
    f.reset();
    $('#modal-host-title').textContent = h ? t('modal.host.editTitle') : t('modal.host.newTitle');
    const credSel = $('#host-credential-id');
    credSel.innerHTML = state.credentials.map((c) => `<option value="${escHtml(c.id)}">${escHtml(c.name)} (${escHtml(c.username)})</option>`).join('');
    const jumpSel = $('#host-jump-id');
    jumpSel.innerHTML = `<option value="">${escHtml(t('modal.host.jumpNone'))}</option>` +
      state.hosts.filter((x) => !h || x.id !== h.id).map((x) => `<option value="${escHtml(x.id)}">${escHtml(x.name)} (${escHtml(x.host)})</option>`).join('');

    if (h) {
      f.id.value = h.id;
      f.name.value = h.name || '';
      f.group.value = h.group || t('host.defaultGroup');
      f.host.value = h.host || '';
      f.port.value = h.port || 22;
      f.username.value = h.username || 'root';
      f.credSource.value = h.credentialId ? 'vault' : 'inline';
      if (h.credentialId) f.credentialId.value = h.credentialId;
      f.authType.value = h.authType || 'password';
      f.jumpHostId.value = h.jumpHostId || '';
      f.startupCmd.value = h.startupCmd || '';
      f.favorite.checked = !!h.favorite;
      f.notes.value = h.notes || '';
      renderIconPicker(h.icon || '');
      $('#host-secret-hint').textContent = h.hasSecret ? t('modal.host.secretSavedHint') : '';
    } else {
      f.group.value = t('host.defaultGroup');
      renderIconPicker('');
      $('#host-secret-hint').textContent = '';
    }
    syncHostFormVisibility();
    openModal('#modal-host');
  }

  function syncHostFormVisibility() {
    const useVault = $('#host-cred-source').value === 'vault';
    $('#host-vault-cred-wrap').classList.toggle('hidden', !useVault);
    $('#host-inline-cred-wrap').classList.toggle('hidden', useVault);
    const authType = $('#host-auth-type').value;
    $('#host-pass-wrap').classList.toggle('hidden', authType !== 'password');
    $('#host-key-wrap').classList.toggle('hidden', authType !== 'key');
  }

  async function deleteHost(h) {
    if (!window.confirm(t('host.confirmDelete', { name: h.name }))) return;
    try {
      await api(`api/hosts/${h.id}`, { method: 'DELETE' });
      await refreshVaultData();
      toast(t('host.deleted'), 'ok');
    } catch (err) {
      toast(err.message, 'err');
    }
  }

  function openCredModal(c = null) {
    const f = $('#form-cred');
    f.reset();
    $('#modal-cred-title').textContent = c ? t('modal.cred.editTitle') : t('modal.cred.newTitle');
    if (c) {
      f.id.value = c.id;
      f.name.value = c.name || '';
      f.username.value = c.username || '';
      f.authType.value = c.authType || 'password';
      f.notes.value = c.notes || '';
      $('#cred-secret-hint').textContent = c.hasSecret ? t('modal.cred.secretSavedHint') : '';
    } else {
      $('#cred-secret-hint').textContent = '';
    }
    const isKey = f.authType.value === 'key';
    $('#cred-pass-wrap').classList.toggle('hidden', isKey);
    $('#cred-key-wrap').classList.toggle('hidden', !isKey);
    openModal('#modal-cred');
  }

  async function deleteCredential(c) {
    if (!window.confirm(t('cred.confirmDelete', { name: c.name }))) return;
    try {
      await api(`api/credentials/${c.id}`, { method: 'DELETE' });
      await refreshVaultData();
      toast(t('cred.deleted'), 'ok');
    } catch (err) {
      toast(err.message, 'err');
    }
  }

  function openSnippetModal(sn = null) {
    const f = $('#form-snippet');
    f.reset();
    if (sn) {
      f.id.value = sn.id;
      f.name.value = sn.name;
      f.category.value = sn.category || t('snippets.defaultCat');
      f.command.value = sn.command;
      f.autoExecute.checked = !!sn.autoExecute;
    } else {
      f.category.value = t('snippets.defaultCat');
    }
    openModal('#modal-snippet');
  }

  async function deleteSnippet(sn) {
    if (!window.confirm(t('snippets.confirmDelete', { name: sn.name }))) return;
    try {
      await api(`api/snippets/${sn.id}`, { method: 'DELETE' });
      await refreshVaultData();
    } catch (err) {
      toast(err.message, 'err');
    }
  }

  function bindUI() {
    $('#btn-toggle-sidebar').addEventListener('click', () => {
      $('#sidebar').classList.toggle('collapsed');
      setTimeout(() => state.sessions.forEach((s) => s.fit.fit()), 100);
    });

    $('#btn-home-tab').addEventListener('click', () => {
      state.activeView = 'home';
      renderWorkspace();
    });

    const tabsStripEl = $('#tabs-container');
    tabsStripEl.addEventListener('wheel', (e) => {
      if (e.deltaY !== 0 && tabsStripEl.scrollWidth > tabsStripEl.clientWidth) {
        e.preventDefault();
        tabsStripEl.scrollLeft += e.deltaY;
      }
    }, { passive: false });

    $$('.side-tab').forEach((t) => {
      t.addEventListener('click', () => {
        $$('.side-tab').forEach((x) => x.classList.remove('active'));
        $$('.side-panel').forEach((x) => x.classList.remove('active'));
        t.classList.add('active');
        $(`#panel-${t.dataset.sidetab}`).classList.add('active');
      });
    });

    $$('[data-layout]').forEach((b) => {
      b.addEventListener('click', () => {
        $$('[data-layout]').forEach((x) => x.classList.remove('active'));
        b.classList.add('active');
        state.layout = b.dataset.layout;
        if (state.paneOrder.length > 0) state.activeView = 'terminal';
        renderWorkspace();
      });
    });

    $('#btn-broadcast').addEventListener('click', () => {
      state.broadcastMode = !state.broadcastMode;
      $('#btn-broadcast').classList.toggle('active', state.broadcastMode);
      renderSessionTabs();
      toast(t(state.broadcastMode ? 'session.broadcastOn' : 'session.broadcastOff'));
    });

    $('#btn-search-term').addEventListener('click', toggleSearchBar);
    $('#btn-find-close').addEventListener('click', () => {
      $('#term-search-bar').classList.add('hidden');
      const s = state.sessions.get(state.focusedSessionId);
      if (s) s.term.focus();
    });
    $('#btn-find-next').addEventListener('click', () => {
      const s = state.sessions.get(state.focusedSessionId);
      if (s) s.search.findNext($('#term-search-input').value);
    });
    $('#btn-find-prev').addEventListener('click', () => {
      const s = state.sessions.get(state.focusedSessionId);
      if (s) s.search.findPrevious($('#term-search-input').value);
    });
    $('#term-search-input').addEventListener('keydown', (e) => {
      const s = state.sessions.get(state.focusedSessionId);
      if (e.key === 'Enter') {
        e.preventDefault();
        if (s) {
          if (e.shiftKey) s.search.findPrevious($('#term-search-input').value);
          else s.search.findNext($('#term-search-input').value);
        }
      } else if (e.key === 'Escape') {
        e.preventDefault();
        $('#term-search-bar').classList.add('hidden');
        if (s) s.term.focus();
      }
    });

    window.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && !$('#modal-backdrop').classList.contains('hidden')) {
        closeAllModals();
        return;
      }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f' && state.focusedSessionId && state.activeView === 'terminal') {
        e.preventDefault();
        toggleSearchBar();
      }
    });
    window.addEventListener('resize', () => {
      state.sessions.forEach((s) => s.fit.fit());
    });

    function openDrawerTab(tab) {
      const drawer = $('#right-drawer');
      const isHidden = drawer.classList.contains('hidden');
      const isSameActive = $(`#dtab-${tab}`).classList.contains('active');
      if (!isHidden && isSameActive) {
        drawer.classList.add('hidden');
      } else {
        drawer.classList.remove('hidden');
        $$('.drawer-tab').forEach((x) => x.classList.remove('active'));
        $$('.drawer-body').forEach((x) => x.classList.remove('active'));
        $(`#dtab-${tab}`).classList.add('active');
        $(`#drawer-${tab}`).classList.add('active');
        if (tab === 'sftp' && state.focusedSessionId) loadSFTP(state.sftpPath || '~');
      }
      setTimeout(() => state.sessions.forEach((s) => s.fit.fit()), 100);
    }

    $('#btn-toggle-sftp').addEventListener('click', () => openDrawerTab('sftp'));
    $('#btn-toggle-snippets').addEventListener('click', () => openDrawerTab('snippets'));
    $('#dtab-sftp').addEventListener('click', () => {
      $$('.drawer-tab').forEach((x) => x.classList.remove('active'));
      $$('.drawer-body').forEach((x) => x.classList.remove('active'));
      $('#dtab-sftp').classList.add('active');
      $('#drawer-sftp').classList.add('active');
      if (state.focusedSessionId) loadSFTP(state.sftpPath || '~');
    });
    $('#dtab-snippets').addEventListener('click', () => {
      $$('.drawer-tab').forEach((x) => x.classList.remove('active'));
      $$('.drawer-body').forEach((x) => x.classList.remove('active'));
      $('#dtab-snippets').classList.add('active');
      $('#drawer-snippets').classList.add('active');
    });
    $('#btn-close-drawer').addEventListener('click', () => {
      $('#right-drawer').classList.add('hidden');
      setTimeout(() => state.sessions.forEach((s) => s.fit.fit()), 100);
    });

    $('#btn-toggle-monitor').addEventListener('click', () => {
      $('#btn-toggle-monitor').classList.toggle('active');
      renderWorkspace();
      fetchMetricsNow();
    });

    $('#btn-open-tab').addEventListener('click', () => {
      if (state.desktop) {
        if (!state.webUrl) return;
        if (window.runtime && typeof window.runtime.BrowserOpenURL === 'function') {
          window.runtime.BrowserOpenURL(state.webUrl);
        } else {
          window.open(state.webUrl, '_blank');
        }
        return;
      }
      window.open(window.location.href, '_blank');
    });

    // Desktop frameless window controls (Wails runtime)
    const winMin = $('#btn-win-min');
    const winMax = $('#btn-win-max');
    const winClose = $('#btn-win-close');
    const syncMaxIcon = async () => {
      if (!winMax || !window.runtime || typeof window.runtime.WindowIsMaximised !== 'function') return;
      try {
        const maxed = await window.runtime.WindowIsMaximised();
        winMax.title = maxed ? t('win.restore') : t('win.max');
        winMax.innerHTML = maxed
          ? '<svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.2"><rect x="1.5" y="3" width="5.5" height="5.5" rx="0.6"/><path d="M3 3V1.5h5.5V7H7"/></svg>'
          : '<svg width="10" height="10" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="1.2"><rect x="1.5" y="1.5" width="7" height="7" rx="0.8"/></svg>';
      } catch (_) {}
    };
    if (winMin) {
      winMin.addEventListener('click', () => window.runtime && window.runtime.WindowMinimise && window.runtime.WindowMinimise());
    }
    if (winMax) {
      winMax.addEventListener('click', () => {
        if (!window.runtime || !window.runtime.WindowToggleMaximise) return;
        window.runtime.WindowToggleMaximise();
        setTimeout(syncMaxIcon, 80);
      });
    }
    if (winClose) {
      winClose.addEventListener('click', () => window.runtime && window.runtime.Quit && window.runtime.Quit());
    }
    const titlebarEl = $('.titlebar');
    if (titlebarEl) {
      titlebarEl.addEventListener('dblclick', (e) => {
        if (!document.documentElement.hasAttribute('data-desktop')) return;
        const prop = window.getComputedStyle(e.target).getPropertyValue('--wails-draggable').trim();
        if (prop === 'drag' && window.runtime && window.runtime.WindowToggleMaximise) {
          window.runtime.WindowToggleMaximise();
          setTimeout(syncMaxIcon, 80);
        }
      });
    }
    window.addEventListener('resize', () => {
      if (document.documentElement.hasAttribute('data-desktop')) syncMaxIcon();
    });

    // Instant quick-connect bar on Home View
    $('#form-instant-bar').addEventListener('submit', (e) => {
      e.preventDefault();
      const raw = ($('#instant-target-input').value || '').trim();
      if (!raw) return;
      let user = 'root';
      let hostPort = raw;
      if (raw.includes('@')) {
        const parts = raw.split('@');
        user = parts[0] || 'root';
        hostPort = parts.slice(1).join('@');
      }
      let host = hostPort;
      let port = 22;
      if (hostPort.includes(':')) {
        const hp = hostPort.split(':');
        host = hp[0];
        port = Number(hp[1]) || 22;
      }
      // Match saved host first!
      const match = state.hosts.find((h) => h.host === host && h.port === port && (!raw.includes('@') || h.username === user));
      if (match) {
        focusOrConnectHost(match);
        return;
      }
      const f = $('#form-quick');
      f.host.value = host;
      f.port.value = port;
      f.username.value = user;
      openModal('#modal-quick');
      f.password.focus();
    });

    // SFTP controls
    $('#sftp-go').addEventListener('click', () => loadSFTP($('#sftp-path').value));
    $('#sftp-path').addEventListener('keydown', (e) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        loadSFTP($('#sftp-path').value);
      }
    });
    $('#sftp-refresh').addEventListener('click', () => loadSFTP(state.sftpPath));
    $('#sftp-home').addEventListener('click', () => loadSFTP('~'));
    $('#sftp-up').addEventListener('click', () => {
      const cur = state.sftpPath || '/';
      const parts = cur.split('/').filter(Boolean);
      parts.pop();
      loadSFTP('/' + parts.join('/'));
    });
    $('#sftp-mkdir').addEventListener('click', async () => {
      const id = state.focusedSessionId;
      if (!id) return;
      const name = (window.prompt(t('sftp.mkdirPrompt')) || '').trim();
      if (!name) return;
      const cur = state.sftpPath && state.sftpPath !== '~' ? state.sftpPath.replace(/\/+$/, '') : '';
      const p = cur ? (cur === '/' ? '/' + name : cur + '/' + name) : name;
      try {
        await api(`api/sftp/${id}/mkdir`, { method: 'POST', body: JSON.stringify({ path: p }) });
        loadSFTP(state.sftpPath);
      } catch (err) {
        toast(t('sftp.mkdirFailed', { msg: err.message }), 'err');
      }
    });
    $('#sftp-file-input').addEventListener('change', (e) => {
      uploadFilesToSFTP(e.target.files);
      e.target.value = '';
    });
    const dz = $('#sftp-dropzone');
    dz.addEventListener('dragover', (e) => { e.preventDefault(); dz.classList.add('dragover'); });
    dz.addEventListener('dragleave', () => dz.classList.remove('dragover'));
    dz.addEventListener('drop', (e) => {
      e.preventDefault();
      dz.classList.remove('dragover');
      if (e.dataTransfer.files.length) uploadFilesToSFTP(e.dataTransfer.files);
    });

    $('#btn-save-file').addEventListener('click', async () => {
      const id = state.focusedSessionId;
      if (!id || !state.editingFilePath) return;
      try {
        await api(`api/sftp/${id}/file`, {
          method: 'PUT',
          body: JSON.stringify({ path: state.editingFilePath, content: $('#editor-textarea').value }),
        });
        toast(t('sftp.saveOk'), 'ok');
        closeAllModals();
        loadSFTP(state.sftpPath);
      } catch (err) {
        toast(t('sftp.saveFailed', { msg: err.message }), 'err');
      }
    });

    $$('.modal-close').forEach((b) => b.addEventListener('click', closeAllModals));
    $('#modal-backdrop').addEventListener('click', closeAllModals);

    $('#host-search').addEventListener('input', renderHosts);
    $('#btn-new-host').addEventListener('click', () => openHostModal(null));
    $('#btn-welcome-add').addEventListener('click', () => openHostModal(null));
    $('#btn-new-cred').addEventListener('click', () => openCredModal(null));
    $('#btn-quick-connect').addEventListener('click', () => {
      $('#form-quick').reset();
      openModal('#modal-quick');
    });
    $('#btn-welcome-quick').addEventListener('click', () => {
      $('#form-quick').reset();
      openModal('#modal-quick');
    });
    $('#btn-import-ssh').addEventListener('click', () => openModal('#modal-import'));
    $('#btn-export-ssh').addEventListener('click', async () => {
      try {
        const res = await api('api/hosts/export-ssh-config');
        if (!res.count) {
          toast(t('modal.export.none'), 'err');
          return;
        }
        $('#export-ssh-meta').textContent = t('modal.export.meta', { count: res.count });
        $('#export-ssh-text').value = res.config || '';
        openModal('#modal-export');
      } catch (err) {
        toast(err.message, 'err');
      }
    });
    $('#btn-copy-export-ssh').addEventListener('click', async () => {
      const el = $('#export-ssh-text');
      const text = el ? el.value : '';
      if (!text) return;
      try {
        if (navigator.clipboard && navigator.clipboard.writeText) {
          await navigator.clipboard.writeText(text);
        } else {
          el.select();
          document.execCommand('copy');
        }
        toast(t('modal.export.copied'), 'ok');
      } catch (_) {
        el.select();
        document.execCommand('copy');
        toast(t('modal.export.copied'), 'ok');
      }
    });
    $('#btn-dl-export-ssh').addEventListener('click', () => {
      const text = $('#export-ssh-text')?.value || '';
      if (!text) return;
      const blob = new Blob([text], { type: 'text/plain;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'config';
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    });
    $('#btn-new-snippet').addEventListener('click', () => openSnippetModal(null));

    $('#host-cred-source').addEventListener('change', syncHostFormVisibility);
    $('#host-auth-type').addEventListener('change', syncHostFormVisibility);
    $('#cred-auth-type').addEventListener('change', (e) => {
      const isKey = e.target.value === 'key';
      $('#cred-pass-wrap').classList.toggle('hidden', isKey);
      $('#cred-key-wrap').classList.toggle('hidden', !isKey);
    });

    $('#form-host').addEventListener('submit', async (e) => {
      e.preventDefault();
      const f = e.target;
      const useVault = !state.storeEdition && f.credSource.value === 'vault';
      const body = {
        name: f.name.value.trim(),
        group: f.group.value.trim() || t('host.defaultGroup'),
        host: f.host.value.trim(),
        port: Number(f.port.value) || 22,
        username: f.username.value.trim(),
        credentialId: useVault ? f.credentialId.value : '',
        authType: state.storeEdition ? 'interactive' : (useVault ? '' : f.authType.value),
        password: (state.storeEdition || useVault) ? '' : f.password.value,
        privateKey: (state.storeEdition || useVault) ? '' : f.privateKey.value,
        passphrase: (state.storeEdition || useVault) ? '' : f.passphrase.value,
        jumpHostId: state.storeEdition ? '' : f.jumpHostId.value,
        startupCmd: f.startupCmd.value.trim(),
        icon: f.icon.value,
        favorite: f.favorite.checked,
        notes: f.notes.value.trim(),
      };
      try {
        if (f.id.value) {
          await api(`api/hosts/${f.id.value}`, { method: 'PUT', body: JSON.stringify(body) });
        } else {
          await api('api/hosts', { method: 'POST', body: JSON.stringify(body) });
        }
        closeAllModals();
        await refreshVaultData();
        toast(t('common.saved'), 'ok');
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    $('#form-cred').addEventListener('submit', async (e) => {
      e.preventDefault();
      const f = e.target;
      const body = {
        name: f.name.value.trim(),
        username: f.username.value.trim(),
        authType: f.authType.value,
        password: f.password.value,
        privateKey: f.privateKey.value,
        passphrase: f.passphrase.value,
        notes: f.notes.value.trim(),
      };
      try {
        if (f.id.value) {
          await api(`api/credentials/${f.id.value}`, { method: 'PUT', body: JSON.stringify(body) });
        } else {
          await api('api/credentials', { method: 'POST', body: JSON.stringify(body) });
        }
        closeAllModals();
        await refreshVaultData();
        toast(t('common.saved'), 'ok');
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    $('#form-quick').addEventListener('submit', async (e) => {
      e.preventDefault();
      const f = e.target;
      const saveHost = f.saveHost.checked;
      if (state.storeEdition) {
        const runtimeSecret = f.password.value;
        const quickHost = {
          host: f.host.value.trim(),
          port: Number(f.port.value) || 22,
          username: f.username.value.trim(),
          authType: 'interactive',
        };
        f.password.value = '';
        closeAllModals();
        await openSession({ quickHost, runtimeSecret, saveHost });
        if (saveHost) refreshVaultData();
        return;
      }
      const quickHost = {
        host: f.host.value.trim(),
        port: Number(f.port.value) || 22,
        username: f.username.value.trim(),
        authType: f.privateKey.value.trim() ? 'key' : 'password',
        password: f.password.value,
        privateKey: f.privateKey.value,
      };
      f.password.value = '';
      closeAllModals();
      await openSession({ quickHost, saveHost });
      if (saveHost) refreshVaultData();
    });

    $('#form-connect-pass').addEventListener('submit', async (e) => {
      e.preventDefault();
      const inp = $('#connect-pass-input');
      const runtimeSecret = inp.value;
      inp.value = '';
      const fn = state.pendingConnect;
      state.pendingConnect = null;
      closeAllModals();
      if (typeof fn === 'function') {
        await fn(runtimeSecret);
      }
    });

    $('#form-snippet').addEventListener('submit', async (e) => {
      e.preventDefault();
      const f = e.target;
      const body = {
        name: f.name.value.trim(),
        category: f.category.value.trim() || t('snippets.defaultCat'),
        command: f.command.value,
        autoExecute: f.autoExecute.checked,
      };
      try {
        if (f.id.value) {
          await api(`api/snippets/${f.id.value}`, { method: 'PUT', body: JSON.stringify(body) });
        } else {
          await api('api/snippets', { method: 'POST', body: JSON.stringify(body) });
        }
        closeAllModals();
        await refreshVaultData();
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    $('#form-import').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        const res = await api('api/hosts/import-ssh-config', {
          method: 'POST',
          body: JSON.stringify({ config: e.target.config.value }),
        });
        if (!res.count) {
          toast(t('modal.import.empty'), 'err');
          return;
        }
        e.target.reset();
        closeAllModals();
        await refreshVaultData();
        toast(t('modal.import.success', { count: res.count }), 'ok');
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    const syncDesktopWebUI = () => {
      const modeSel = $('#set-web-listen-mode');
      const portInput = $('#set-web-listen-port');
      const statusEl = $('#desktop-web-status');
      if (modeSel && portInput) {
        portInput.disabled = modeSel.value === 'off';
      }
      if (statusEl) {
        if (state.webErr) {
          statusEl.textContent = state.webErr;
          statusEl.style.color = 'var(--danger)';
        } else if (state.webUrl) {
          statusEl.textContent = t('modal.settings.webListeningAt', { url: state.webUrl });
          statusEl.style.color = '';
        } else {
          statusEl.textContent = t('modal.settings.webClosed');
          statusEl.style.color = '';
        }
      }
    };
    const webModeSel = $('#set-web-listen-mode');
    if (webModeSel) webModeSel.addEventListener('change', syncDesktopWebUI);

    const updateBadge = $('#btn-update-badge');
    if (updateBadge) {
      updateBadge.addEventListener('click', () => {
        if (state.updateInfo && state.updateInfo.url) openExternalURL(state.updateInfo.url);
      });
    }
    const checkUpdateBtn = $('#btn-check-update');
    if (checkUpdateBtn) {
      checkUpdateBtn.addEventListener('click', () => checkForUpdates(true));
    }

    $('#btn-settings').addEventListener('click', () => {
      const f = $('#form-settings');
      if (f.language) f.language.value = state.settings.language || 'auto';
      f.theme.value = state.settings.theme || 'dark';
      f.terminalTheme.value = state.settings.terminalTheme || 'tokyo-night';
      f.fontSize.value = state.settings.fontSize || 14;
      f.scrollback.value = state.settings.scrollback || 5000;
      f.monitorIntervalSec.value = state.settings.monitorIntervalSec ?? 3;
      f.strictHostKeyVerify.checked = !!state.settings.strictHostKeyVerify;
      if (f.webListenMode) f.webListenMode.value = state.settings.webListenMode || 'local';
      if (f.webListenPort) f.webListenPort.value = state.settings.webListenPort || 8822;
      syncDesktopWebUI();
      syncUpdateUI();
      $('#vault-pass-input').value = '';
      openModal('#modal-settings');
    });

    $('#form-settings').addEventListener('submit', async (e) => {
      e.preventDefault();
      const f = e.target;
      try {
        const payload = {
          language: f.language ? f.language.value : 'auto',
          theme: f.theme.value,
          terminalTheme: f.terminalTheme.value,
          fontSize: Number(f.fontSize.value) || 14,
          scrollback: Number(f.scrollback.value) || 5000,
          monitorIntervalSec: Number(f.monitorIntervalSec.value),
          strictHostKeyVerify: f.strictHostKeyVerify.checked,
        };
        if (state.desktop && f.webListenMode) {
          payload.webListenMode = f.webListenMode.value;
          payload.webListenPort = Number(f.webListenPort.value) || 8822;
        }
        const updated = await api('api/settings', {
          method: 'PUT',
          body: JSON.stringify(payload),
        });
        state.settings = { ...state.settings, ...updated };
        I18N.setLang(state.settings.language || 'auto');
        if (state.desktop) {
          state.webUrl = updated.webUrl || '';
          state.webErr = updated.webErr || '';
          syncDesktopWebUI();
        }
        applyThemeAndSettings();
        applyLanguageUI();
        closeAllModals();
        if (updated.webErr) {
          toast(t('modal.settings.savedWarnToast', { msg: updated.webErr }), 'err');
        } else {
          toast(t('modal.settings.savedToast'), 'ok');
        }
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    $('#btn-toggle-vault-lock').addEventListener('click', async () => {
      const pass = $('#vault-pass-input').value;
      const enable = !state.settings.vaultLockEnabled;
      try {
        const res = await api('api/vault/lock-config', {
          method: 'POST',
          body: JSON.stringify({ enable, passphrase: pass }),
        });
        state.settings = { ...state.settings, ...res.settings };
        state.locked = res.locked;
        applyThemeAndSettings();
        toast(t(enable ? 'modal.settings.vaultEnabledToast' : 'modal.settings.vaultDisabledToast'), 'ok');
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    $('#btn-vault-lock-state').addEventListener('click', async () => {
      try {
        await api('api/vault/lock', { method: 'POST' });
        state.locked = true;
        renderLockOverlay();
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    $('#form-unlock-vault').addEventListener('submit', async (e) => {
      e.preventDefault();
      try {
        await api('api/vault/unlock', {
          method: 'POST',
          body: JSON.stringify({ passphrase: $('#unlock-pass-input').value }),
        });
        $('#unlock-pass-input').value = '';
        state.locked = false;
        renderLockOverlay();
        await refreshVaultData();
        await restoreActiveSessions();
      } catch (err) {
        toast(err.message, 'err');
      }
    });

    $$('#mobile-keybar .vkey').forEach((btn) => {
      btn.addEventListener('click', () => {
        const s = state.sessions.get(state.focusedSessionId);
        if (!s) return;
        if (btn.dataset.mod === 'ctrl') {
          s.modCtrl = !s.modCtrl;
          btn.classList.toggle('active', s.modCtrl);
          s.term.focus();
          return;
        }
        if (btn.dataset.mod === 'alt') {
          s.modAlt = !s.modAlt;
          btn.classList.toggle('active', s.modAlt);
          s.term.focus();
          return;
        }
        if (btn.dataset.key === 'esc') sendTerminalInput(s, '\x1b');
        else if (btn.dataset.key === 'tab') sendTerminalInput(s, '\t');
        else if (btn.dataset.seq) {
          const decoded = btn.dataset.seq.replace(/\\x([0-9a-fA-F]{2})/g, (_, h) => String.fromCharCode(parseInt(h, 16)));
          sendTerminalInput(s, decoded);
        }
        s.term.focus();
      });
    });
  }

  function toggleSearchBar() {
    const bar = $('#term-search-bar');
    bar.classList.toggle('hidden');
    if (!bar.classList.contains('hidden')) $('#term-search-input').focus();
  }

  init();
})();
