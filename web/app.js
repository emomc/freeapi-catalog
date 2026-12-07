const byID = (id) => document.getElementById(id);
const labels = {
  recurring: '持续免费档', always: '长期免费模型', trial: '一次性试用',
  limited: '限时免费', unknown: '待确认',
};
const modalities = {
  text: '文本', code: '编程', reasoning: '推理', vision: '视觉', image: '生图',
  audio: '语音', stt: '语音识别', tts: '语音合成', embeddings: '向量嵌入',
  rerank: '重排序', ocr: 'OCR', video: '视频', moderation: '内容审核',
};
const logos = {
  openrouter: 'OR', groq: 'Gq', 'google-gemini': 'G', 'zai-glm': 'Z',
  'cloudflare-workers-ai': 'CF', siliconflow: 'SF', modelscope: 'MS',
  'nvidia-nim': 'NV', huggingface: 'HF', 'alibaba-model-studio': 'A',
};
const quotaPreviews = {
  openrouter: '免费模型 50 请求/天 · 20 请求/分钟',
  groq: '免费档按模型设限，额度按组织统计',
  'google-gemini': '按模型和项目分配，见 AI Studio',
  'cloudflare-workers-ai': '共享 10,000 Neurons/天',
  'zai-glm': '指定 GLM Flash 模型免费',
  siliconflow: '部分免费模型，需实名认证',
  'alibaba-model-studio': '部分模型有一次性试用额度，按地区区分',
};
const commercialLabels = {allowed: '允许，遵循服务条款', restricted: '来源标注有限制', conditional: '有条件允许'};
const urlState = new URLSearchParams(location.search);
const state = {
  view: urlState.get('view') === 'providers' ? 'providers' : 'models',
  q: (urlState.get('q') || '').slice(0, 120),
  tier: urlState.get('tier') || '',
  modality: urlState.get('modality') || '',
  provider: urlState.get('provider') || '',
  nocard: urlState.get('nocard') === '1',
  page: Number.parseInt(urlState.get('page'), 10) || 1,
};
const filterIDs = ['tier', 'modality', 'provider', 'nocard'];
const detail = byID('detail');
const tableHead = byID('table-head');
const tableBody = byID('table-body');
const formatNumber = new Intl.NumberFormat('zh-CN');
let currentRequest;
let searchTimer;
let catalog;
let detailItem;
let errorState = false;

function escapeHTML(value) {
  return String(value ?? '').replace(/[&<>"']/g, (character) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
  }[character]));
}

function externalLink(value, label) {
  if (!value) return '';
  try {
    const url = new URL(value);
    if (url.protocol === 'https:' || url.protocol === 'http:') {
      return `<a href="${escapeHTML(url.href)}" target="_blank" rel="noopener noreferrer">${escapeHTML(label)}</a>`;
    }
  } catch {
    return '';
  }
  return '';
}

function chip(tier) {
  return `<span class="chip ${escapeHTML(tier)}">${labels[tier] || labels.unknown}</span>`;
}

function modalityText(values, limit = Infinity) {
  if (!values?.length) return '未标注';
  const all = values.map((item) => modalities[item] || item);
  const extra = all.length > limit ? ` +${all.length - limit}` : '';
  return escapeHTML(`${all.slice(0, limit).join(' · ')}${extra}`);
}

function fieldsList(values) {
  const entries = values.filter(({value}) => value !== null && value !== undefined && value !== '');
  if (!entries.length) return '';
  return `<dl class="detail-list">${entries.map(({label, value}) =>
    `<div><dt>${escapeHTML(label)}</dt><dd>${escapeHTML(value)}</dd></div>`).join('')}</dl>`;
}

function paragraph(value, className = '') {
  return value ? `<p class="${className}">${escapeHTML(value)}</p>` : '';
}

function triState(value, yes, no) {
  if (value === true) return yes;
  if (value === false) return no;
  return '未确认';
}

function shortQuota(row) {
  const {provider, model} = row;
  if (!model) return quotaPreviews[provider.id] || provider.summary || '查看供应商文档';
  if (provider.id === 'google-gemini') return '按模型和项目分配，见 AI Studio';
  if (provider.id === 'openrouter' && model.name.endsWith(':free')) return '50 请求/天 · 20 请求/分钟';
  if (model.tier === 'trial' && model.cost) return model.cost;
  const sorted = ['RPD', 'RPM', 'TPD', '额度说明', 'TPM'].flatMap((label) =>
    (model.limits || []).filter((quota) => quota.label === label));
  if (sorted.length) {
    return sorted.slice(0, 2).map(({label, value}) => label === '额度说明' ? value : `${value} ${label}`).join(' · ');
  }
  return model.cost && model.cost !== '$0' ? model.cost : '查看适用额度';
}

function renderTable(data) {
  const providerView = state.view === 'providers';
  tableHead.innerHTML = `<tr>
    <th scope="col" class="name-cell">${providerView ? '供应商' : '模型 / 供应商'}</th>
    <th scope="col" class="type-cell">免费类型</th>
    <th scope="col" class="modality-cell">能力</th>
    <th scope="col" class="quota-cell">${providerView ? '平台免费额度' : '免费额度与限速'}</th>
    <th scope="col" class="end-cell"><span class="sr-only">操作</span></th>
  </tr>`;
  tableBody.innerHTML = data.items.map((row, index) => {
    const {provider: p, model: m} = row;
    const name = m?.name || p.name;
    const initials = logos[p.id] || p.name.split(/\s+/).slice(0, 2).map((part) => part[0]).join('').toUpperCase();
    const sub = m ? p.name : `${formatNumber.format(p.modelCount)} 条模型记录`;
    const badge = chip(m?.tier || p.tier);
    return `<tr>
      <td><button class="entry-name" type="button" data-row="${index}"><span class="logo ${escapeHTML(p.id)}" aria-hidden="true">${escapeHTML(initials)}</span><span class="entry-text"><span>${escapeHTML(name)}</span><span class="entry-sub">${escapeHTML(sub)}</span></span></button><div class="mobile-badge">${badge}</div></td>
      <td class="type-cell">${badge}</td>
      <td class="modality-cell">${modalityText(m ? m.modalities : p.modalities, 2)}</td>
      <td><span class="quota-value">${escapeHTML(shortQuota(row))}</span></td>
      <td class="end-cell"><button class="detail-link" type="button" data-row="${index}" aria-label="查看 ${escapeHTML(name)} 的详情">详情</button></td>
    </tr>`;
  }).join('');
}

function render(data) {
  const {meta} = data;
  byID('model-count').textContent = formatNumber.format(meta.models);
  byID('provider-count').textContent = formatNumber.format(meta.providers);
  byID('recurring-count').textContent = formatNumber.format(meta.recurring);
  byID('snapshot').textContent = `数据快照 ${meta.modelDate}`;
  if (byID('provider').options.length === 1) {
    const collator = new Intl.Collator(['zh-CN', 'en'], {numeric: true});
    for (const item of [...meta.options].sort((a, b) => collator.compare(a.name, b.name))) {
      byID('provider').add(new Option(item.name, item.id));
    }
    byID('provider').value = state.provider;
  }
  renderTable(data);
  byID('table-scroll').hidden = data.total === 0;
  byID('empty').hidden = data.total > 0;
  byID('empty-title').textContent = '没有找到匹配结果';
  byID('empty-text').textContent = '试试其他关键词，或清除筛选条件。';
  byID('empty-action').textContent = '清除筛选';
  byID('result-count').textContent = `${formatNumber.format(data.total)} 条结果`;
  byID('page-summary').textContent = `第 ${data.page} / ${data.pages} 页`;
  byID('pagination').hidden = data.pages <= 1;
  byID('previous').disabled = data.page <= 1;
  byID('next').disabled = data.page >= data.pages;
}

function renderView() {
  const providerView = state.view === 'providers';
  const title = providerView ? '供应商' : '模型目录';
  byID('breadcrumb').textContent = title;
  byID('catalog-title').textContent = title;
  byID('provider-filter').hidden = providerView;
  byID('search').placeholder = providerView ? '搜索供应商或能力…' : '搜索模型、供应商或关键字…';
  for (const button of document.querySelectorAll('[data-view]')) {
    if (button.dataset.view === state.view) button.setAttribute('aria-current', 'page');
    else button.removeAttribute('aria-current');
  }
}

function paramsForState() {
  const params = new URLSearchParams();
  for (const key of ['q', 'tier', 'modality', 'provider']) {
    if (state[key]) params.set(key, state[key]);
  }
  if (state.view !== 'models') params.set('view', state.view);
  if (state.nocard) params.set('nocard', '1');
  if (state.page > 1) params.set('page', String(state.page));
  return params;
}

async function load() {
  clearTimeout(searchTimer);
  currentRequest?.abort();
  const request = new AbortController();
  currentRequest = request;
  const params = paramsForState();
  renderView();
  byID('results').setAttribute('aria-busy', 'true');
  try {
    const response = await fetch(`/api/catalog?${params}`, {signal: request.signal});
    if (!response.ok) throw new Error('Directory request failed');
    const data = await response.json();
    if (request !== currentRequest) return;
    catalog = data;
    errorState = false;
    state.page = data.page;
    const query = paramsForState().toString();
    history.replaceState(null, '', query ? `/?${query}` : '/');
    render(data);
  } catch (error) {
    if (request !== currentRequest || error.name === 'AbortError') return;
    errorState = true;
    byID('table-scroll').hidden = true;
    byID('pagination').hidden = true;
    byID('empty').hidden = false;
    byID('empty-title').textContent = '目录加载失败';
    byID('empty-text').textContent = '确认本地程序仍在运行，然后重试。';
    byID('empty-action').textContent = '重试';
    byID('result-count').textContent = '加载失败';
  } finally {
    if (request === currentRequest) byID('results').setAttribute('aria-busy', 'false');
  }
}

function syncFields() {
  byID('search').value = state.q;
  byID('nocard').checked = state.nocard;
  for (const key of ['tier', 'modality', 'provider']) {
    byID(key).value = state[key];
    if (!byID(key).value) byID(key).selectedIndex = 0;
  }
}

function resetFilters() {
  Object.assign(state, {q: '', tier: '', modality: '', provider: '', nocard: false, page: 1});
  syncFields();
}

function switchView(view) {
  state.view = view;
  state.provider = '';
  state.page = 1;
  syncFields();
  load();
}

function showDetails(row) {
  detailItem = row;
  const {provider: p, model: m} = row;
  byID('detail-label').textContent = m ? '模型详情' : '供应商详情';
  const context = m?.context ? [{label: '上下文窗口', value: m.context}] : [];
  const confirmed = p.verified === false ? ' · 来源待复核' : '';
  const modelSection = m ? `<section class="detail-section">
    <h3>模型额度与规格</h3>
    ${paragraph(m.cost)}${fieldsList([...context, ...(m.limits || [])])}
    ${paragraph(p.id === 'google-gemini' ? 'Gemini 模型的限额按项目和档位分配，在 AI Studio 查看。' : m.scope, 'scope')}
    <div class="detail-actions">${externalLink(m.docs, '模型或限速文档')}${externalLink(m.source, '模型数据来源')}</div>
  </section>` : '';

  byID('detail-body').innerHTML = `
    <h2 id="detail-title">${escapeHTML(m?.name || p.name)}</h2>
    <p class="detail-caption">${m ? `${escapeHTML(p.name)} · ` : ''}${modalityText(m ? m.modalities : p.modalities)}</p>
    ${chip(m?.tier || p.tier)}
    ${modelSection}
    <section class="detail-section"><h3>${m ? '供应商免费档与共享限制' : '免费额度与使用限制'}</h3>
      ${paragraph(p.summary) || '<p>来源未给出额度概述。</p>'}
      ${paragraph(p.rate)}
      ${fieldsList(p.limits || [])}${paragraph(p.limitScope, 'scope')}
      ${p.limitDocs && p.limitDocs !== p.docs ? `<div class="detail-actions">${externalLink(p.limitDocs, '额度来源')}</div>` : ''}
      ${p.expires ? paragraph(`有效期或重置：${p.expires}`) : ''}
      ${p.noExpiry && !p.expires ? '<p class="scope">来源标注该额度无固定到期日。</p>' : ''}
    </section>
    <section class="detail-section"><h3>接入条件</h3>
      ${fieldsList([
        {label: '支付卡', value: triState(p.card, '需要', '免绑卡')},
        {label: '手机验证', value: triState(p.phone, '需要', '无需')},
        {label: 'OpenAI 兼容', value: triState(p.openai, '支持', '来源标注不支持')},
        {label: '商用条件', value: commercialLabels[p.commercial] || '未确认'},
      ])}
      ${paragraph(p.commercialTerms, 'scope')}
      ${p.baseUrl ? `<div class="base-url"><code>${escapeHTML(p.baseUrl)}</code><button class="secondary-button" type="button" data-copy>复制地址</button></div>` : ''}
      <div class="detail-actions">${externalLink(p.docs, '供应商文档')}${externalLink(p.keyUrl, '申请 API Key')}${p.modelDocs !== m?.docs && p.modelDocs !== p.docs ? externalLink(p.modelDocs, '模型目录文档') : ''}${externalLink(p.cardSource, '绑卡条件来源')}</div>
    </section>
    ${p.notes ? `<section class="detail-section"><h3>使用说明</h3>${paragraph(p.notes)}</section>` : ''}
    <section class="detail-section"><h3>来源与核验日期</h3>
      ${paragraph(m?.checked ? `模型记录：${m.checked}` : '')}
      ${paragraph(`供应商记录：${p.checked || '未提供'}${confirmed}`)}
      <div class="detail-actions">${externalLink(p.source, '供应商数据来源')}${p.modelCount > 0 && !m ? '<button class="secondary-button" type="button" data-provider-models>查看该供应商模型</button>' : ''}</div>
    </section>`;
  detail.showModal();
  byID('detail-body').scrollTop = 0;
}

function showSources() {
  const meta = catalog?.meta;
  byID('detail-label').textContent = '目录说明';
  byID('detail-body').innerHTML = `<h2 id="detail-title">数据来源</h2>
    <section class="detail-section"><h3>Free LLM API Hub</h3><p>供应商资料、免费类型、限制和部分模型示例。${meta ? `快照日期 ${escapeHTML(meta.hubDate)}。` : ''}</p><div class="detail-actions">${externalLink('https://github.com/pacocartones/free-llm-api-hub', 'GitHub 仓库')}</div></section>
    <section class="detail-section"><h3>Free Inference</h3><p>API 模型、上下文窗口与模型限额。${meta ? `快照日期 ${escapeHTML(meta.modelDate)}。` : ''}</p><div class="detail-actions">${externalLink('https://github.com/surendranb/free-inference', 'GitHub 仓库')}</div></section>
    <section class="detail-section"><h3>额度单位</h3><p>RPM 与 RPD 分别表示每分钟和每天请求数。TPM 与 TPD 分别表示每分钟和每天的 Token 数。积分、Neuron 和试用金沿用供应商自己的单位。</p><div class="detail-actions"><a href="/licenses" target="_blank" rel="noopener">开源许可</a></div></section>`;
  detail.showModal();
  byID('detail-body').scrollTop = 0;
}

byID('filters').addEventListener('submit', (event) => { event.preventDefault(); load(); });
byID('search').addEventListener('input', () => {
  state.q = byID('search').value.trim();
  state.page = 1;
  clearTimeout(searchTimer);
  searchTimer = setTimeout(load, 135);
});
for (const key of filterIDs) {
  byID(key).addEventListener('change', () => {
    state[key] = key === 'nocard' ? byID(key).checked : byID(key).value;
    state.page = 1;
    load();
  });
}
for (const button of document.querySelectorAll('[data-view], [data-stat]')) {
  button.addEventListener('click', () => switchView(button.dataset.view || button.dataset.stat));
}
byID('previous').addEventListener('click', () => { state.page--; load(); });
byID('next').addEventListener('click', () => { state.page++; load(); });
byID('empty-action').addEventListener('click', () => { if (!errorState) resetFilters(); load(); });
byID('source-button').addEventListener('click', showSources);
tableBody.addEventListener('click', (event) => {
  const button = event.target.closest('[data-row]');
  if (button && catalog?.items[button.dataset.row]) showDetails(catalog.items[button.dataset.row]);
});
detail.querySelector('.close-button').addEventListener('click', () => detail.close());
detail.addEventListener('click', async (event) => {
  if (event.target === detail) detail.close();
  const copy = event.target.closest('[data-copy]');
  if (copy && detailItem?.provider.baseUrl) {
    try {
      await navigator.clipboard.writeText(detailItem.provider.baseUrl);
      copy.textContent = '已复制';
    } catch {
      copy.textContent = '请手动复制';
    }
  }
  if (event.target.closest('[data-provider-models]') && detailItem) {
    detail.close();
    resetFilters();
    state.view = 'models';
    state.provider = detailItem.provider.id;
    syncFields();
    load();
  }
});
document.addEventListener('keydown', (event) => {
  if (event.key === '/' && !event.altKey && !event.ctrlKey && !event.metaKey && !detail.open &&
    !event.target.closest('input, textarea, select, [contenteditable]')) {
    event.preventDefault();
    byID('search').focus();
  }
});

for (const key of ['tier', 'modality']) {
  if (![...byID(key).options].some((option) => option.value === state[key])) state[key] = '';
}
if (state.view === 'providers') state.provider = '';
syncFields();
load();
