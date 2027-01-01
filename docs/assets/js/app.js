// Main Application JavaScript for TheSecretJuice v5 Docs

const REPO_URL = 'https://github.com/mini-page/TheSecretJuice';
let modulesData = [];
let currentFilter = 'all';

async function loadModules() {
  // Opening via double-click (file://) blocks fetch(); use the offline bundle directly.
  if (window.location.protocol === 'file:' && Array.isArray(window.JUICE_CATALOG)) {
    modulesData = window.JUICE_CATALOG;
    return modulesData;
  }

  try {
    const response = await fetch('assets/data/modules.json');
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }
    modulesData = await response.json();
    return modulesData;
  } catch (error) {
    if (Array.isArray(window.JUICE_CATALOG)) {
      modulesData = window.JUICE_CATALOG;
      return modulesData;
    }
    console.error('Error loading modules:', error);
    const container = document.getElementById('modulesContainer');
    if (container) {
      container.innerHTML = `
        <div style="grid-column: 1 / -1; padding: 4rem; text-align: center;">
          <i class="fas fa-exclamation-circle" style="font-size: 3rem; color: var(--error); margin-bottom: 1rem;"></i>
          <h3 style="color: var(--text);">Failed to Load Catalog</h3>
          <p style="color: var(--text-dim); margin: 1rem 0;">${escapeText(error.message)}</p>
          <p style="color: var(--text-dimmer);">Tip: run <code>.\\scripts\\build-docs-bundle.ps1</code> or serve <code>docs/</code> with <code>python -m http.server 8000</code>.</p>
        </div>
      `;
    }
    return [];
  }
}

function escapeText(str) {
  return typeof sanitizeHTML !== 'undefined'
    ? sanitizeHTML(String(str ?? ''))
    : String(str ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

function escapeAttr(str) {
  return typeof sanitizeAttribute !== 'undefined'
    ? sanitizeAttribute(String(str ?? ''))
    : String(str ?? '').replace(/[&<>"'/]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#x27;', '/': '&#x2F;' }[c]));
}

function safeHref(url) {
  return typeof sanitizeURL !== 'undefined' ? sanitizeURL(url) : url;
}

document.addEventListener('DOMContentLoaded', async () => {
  const modulesContainer = document.getElementById('modulesContainer');
  if (modulesContainer) {
    modulesContainer.innerHTML = `
      <div style="grid-column: 1 / -1; padding: 4rem; text-align: center;">
        <i class="fas fa-spinner fa-spin" style="font-size: 3rem; color: var(--primary); margin-bottom: 1rem;"></i>
        <h3 style="color: var(--text);">Loading catalog...</h3>
      </div>
    `;
  }

  await loadModules();

  if (modulesContainer && modulesData.length > 0) {
    const params = new URLSearchParams(window.location.search);
    const urlType = params.get('type');
    if (urlType && ['all', 'module', 'preset', 'pack'].includes(urlType)) {
      currentFilter = urlType;
    }
    applyFilters();
    updateFilterButtons();
  }

  initSearch();
  initMobileMenu();
  highlightCurrentPage();
});

function initSearch() {
  const searchInput = document.getElementById('searchInput');
  if (!searchInput) return;

  searchInput.addEventListener('input', () => {
    if (typeof rateLimiter !== 'undefined' && !rateLimiter.canMakeRequest()) {
      return;
    }
    applyFilters();
  });
}

function filterModules(type) {
  currentFilter = type || 'all';
  updateFilterButtons();
  applyFilters();
}

function updateFilterButtons() {
  document.querySelectorAll('[data-filter]').forEach(btn => {
    const active = btn.getAttribute('data-filter') === currentFilter;
    btn.classList.toggle('btn-primary', active);
    btn.classList.toggle('btn-outline', !active);
  });
}

function applyFilters() {
  const searchInput = document.getElementById('searchInput');
  const rawQuery = searchInput ? searchInput.value.trim() : '';
  const query = (typeof validateSearchInput !== 'undefined' && rawQuery)
    ? validateSearchInput(rawQuery).toLowerCase()
    : rawQuery.toLowerCase().replace(/[<>]/g, '');

  let filtered = modulesData.filter(m => {
    if (currentFilter === 'pack') return m.isPack === true;
    if (currentFilter === 'preset') return m.isPreset === true;
    if (currentFilter === 'module') return !m.isPack && !m.isPreset;
    return true;
  });

  if (query) {
    filtered = filtered.filter(module => {
      const keywords = Array.isArray(module.keywords) ? module.keywords : [];
      const commands = Array.isArray(module.commands) ? module.commands : [];
      const aliases = Array.isArray(module.aliases) ? module.aliases : [];
      return (
        String(module.id || '').toLowerCase().includes(query) ||
        String(module.name || '').toLowerCase().includes(query) ||
        String(module.description || '').toLowerCase().includes(query) ||
        String(module.category || '').toLowerCase().includes(query) ||
        keywords.some(k => String(k).toLowerCase().includes(query)) ||
        commands.some(c => String(c).toLowerCase().includes(query)) ||
        aliases.some(a => String(a).toLowerCase().includes(query))
      );
    });
  }

  const countEl = document.getElementById('resultsCount');
  if (countEl) {
    countEl.textContent = `Showing ${filtered.length} of ${modulesData.length} items`;
  }
  displayModules(filtered);
}

function displayModules(modules) {
  const container = document.getElementById('modulesContainer');
  if (!container) return;

  if (modules.length === 0) {
    container.innerHTML = `
      <div class="text-center" style="grid-column: 1 / -1; padding: 4rem;">
        <i class="fas fa-search" style="font-size: 3rem; color: var(--text-dimmer); margin-bottom: 1rem;"></i>
        <h3 style="color: var(--text-dim);">No matches found</h3>
        <p style="color: var(--text-dimmer);">Try another search term or switch the filter tab.</p>
      </div>
    `;
    return;
  }

  container.innerHTML = modules.map(module => createModuleCard(module)).join('');
}

function getModuleDocUrl(module) {
  if (module.pageUrl) return module.pageUrl;
  const typeParam = module.isPack ? '&type=pack' : (module.isPreset ? '&type=guide' : '&type=module');
  return `module.html?name=${encodeURIComponent(module.id)}${typeParam}`;
}

function getRepoFolderUrl(module) {
  if (!module.repoPath) return REPO_URL;
  const kind = /\.[a-z0-9]+$/i.test(module.repoPath) ? 'blob' : 'tree';
  return `${REPO_URL}/${kind}/main/${module.repoPath}`;
}

function navigateToModule(id, type = 'module') {
  const found = modulesData.find(m => m.id === id);
  if (found && found.pageUrl) {
    window.location.href = found.pageUrl;
    return;
  }
  const typeParam = type ? `&type=${encodeURIComponent(type)}` : '';
  window.location.href = `module.html?name=${encodeURIComponent(id)}${typeParam}`;
}

function createModuleCard(module) {
  const isPack = module.isPack === true;
  const isPreset = module.isPreset === true;
  const safeName = escapeText(module.name);
  const safeDesc = escapeText(module.description);
  const safeCat = escapeText(module.category);
  const safeIcon = escapeAttr(module.icon || 'fa-cube');
  const safeVer = module.version ? `<span class="badge badge-outline" style="color: var(--text-dim); font-size: 0.7rem;">v${escapeText(module.version)}</span>` : '';

  let tagBadge = '';
  if (isPack) tagBadge = '<span class="badge-pack">Legacy Pack</span>';
  else if (isPreset) tagBadge = '<span class="badge badge-secondary" style="margin-left:0.5rem;">Theme</span>';
  else if (module.defaultEnabled === false) tagBadge = '<span class="badge badge-warning" style="margin-left:0.5rem;">Off by default</span>';

  const cmds = Array.isArray(module.commands) ? module.commands : [];
  const cmdBadges = cmds.slice(0, 4).map(c => `<span class="cmd-pill">${escapeText(c)}</span>`).join('');
  const platforms = Array.isArray(module.platforms)
    ? module.platforms.map(p => (p === 'windows' ? 'Win' : p === 'darwin' ? 'macOS' : 'Linux')).join(' · ')
    : '';

  const docUrl = getModuleDocUrl(module);
  const repoUrl = getRepoFolderUrl(module);
  const repoLabel = module.repoPath ? escapeText(module.repoPath + '/') : 'repo root';

  return `
    <article class="module-card fade-in ${isPack ? 'pack-card' : ''}">
      <div style="display:flex; justify-content:space-between; align-items:flex-start; gap:0.75rem;">
        <div class="module-icon" style="margin-bottom:1rem;">
          <i class="fas ${safeIcon}"></i>
        </div>
        <div style="display:flex; gap:0.4rem; align-items:center; flex-wrap:wrap; justify-content:flex-end;">
          ${safeVer}
          ${platforms ? `<span class="platform-pill">${escapeText(platforms)}</span>` : ''}
        </div>
      </div>

      <h3 class="module-title" style="flex-wrap:wrap; gap:0.35rem; margin-bottom:0.6rem;">
        <span>${safeName}</span>${tagBadge}
      </h3>
      <p class="module-description" style="margin-bottom:1rem;">${safeDesc}</p>

      ${cmdBadges ? `<div class="cmd-pill-row" style="margin-bottom:1rem;">${cmdBadges}</div>` : ''}

      <div class="module-meta" style="padding-top:0.75rem; border-top:1px solid var(--border); margin-bottom:1rem;">
        <span class="module-category"><i class="fas fa-tag"></i> ${safeCat}</span>
        <span class="module-category" title="In-repo path"><i class="fas fa-folder-open"></i> <code>${repoLabel}</code></span>
      </div>

      <div style="display:flex; gap:0.6rem; flex-wrap:wrap;">
        <a href="${escapeAttr(safeHref(docUrl))}" class="btn btn-secondary btn-sm" style="flex:1; text-align:center;">
          <i class="fas fa-book-open"></i> Read Docs
        </a>
        <a href="${escapeAttr(safeHref(repoUrl))}" target="_blank" rel="noopener noreferrer" class="btn btn-outline btn-sm" style="flex:0 0 auto;">
          <i class="fab fa-github"></i> Source
        </a>
      </div>
    </article>
  `;
}

function initMobileMenu() {
  const menuToggle = document.getElementById('mobileMenuToggle');
  const nav = document.querySelector('.navbar-nav');
  if (menuToggle && nav) {
    menuToggle.addEventListener('click', () => {
      nav.classList.toggle('open');
    });
  }
}

function highlightCurrentPage() {
  const currentPath = window.location.pathname.split('/').pop() || 'index.html';
  const navLinks = document.querySelectorAll('.navbar-nav a');
  navLinks.forEach(link => {
    const href = link.getAttribute('href');
    if (href === currentPath || (currentPath === '' && href === 'index.html')) {
      link.classList.add('active');
    }
  });
}

function copyCode(button) {
  const codeBlock = button.parentElement.querySelector('code');
  if (!codeBlock) return;
  const text = codeBlock.textContent;
  navigator.clipboard.writeText(text).then(() => {
    const originalHTML = button.innerHTML;
    button.innerHTML = '<i class="fas fa-check"></i> Copied!';
    button.style.background = 'var(--success)';
    setTimeout(() => {
      button.innerHTML = originalHTML;
      button.style.background = '';
    }, 1800);
  });
}

document.querySelectorAll('a[href^="#"]').forEach(anchor => {
  anchor.addEventListener('click', function (e) {
    const href = this.getAttribute('href');
    if (!href || href === '#') return;
    const target = document.querySelector(href);
    if (target) {
      e.preventDefault();
      target.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  });
});
