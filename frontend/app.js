/* ==============================================
   DIYORA BAGS — Frontend App
   Backend: Go REST API  →  http://localhost:8080
   ============================================== */

// ── CONFIG ──────────────────────────────────────
const API_BASE = '/api';  // Go server bilan bir hostda ishlaydi

// ── STATE ───────────────────────────────────────
const State = {
  user:       JSON.parse(localStorage.getItem('diyora_user') || 'null'),
  token:      localStorage.getItem('diyora_token') || null,
  cart:       JSON.parse(localStorage.getItem('diyora_cart') || '[]'),
  products:   [],
  categories: [],
  orders:     [],
  currentPage: 'home',
};

// ── API HELPER ───────────────────────────────────
async function api(path, options = {}) {
  const url = API_BASE + path;
  const headers = {
    'Content-Type': 'application/json',
    ...(State.token ? { Authorization: `Bearer ${State.token}` } : {}),
    ...options.headers,
  };
  const res = await fetch(url, { ...options, headers });
  const json = await res.json();
  if (!res.ok) throw new Error(json.error || `HTTP ${res.status}`);
  return json.data !== undefined ? json.data : json;
}

// ── FORMAT ──────────────────────────────────────
const fmt = (price) =>
  new Intl.NumberFormat('uz-UZ').format(price) + " so'm";

// ── EMOJI MAP ───────────────────────────────────
const EMOJIS = ['👜','💼','👛','🎒','🛍️','💎','✨','💫','🌸'];
const emojiFor = (id) => EMOJIS[(id - 1) % EMOJIS.length];

// ══════════════════════════════════════════════════
//  PRODUCTS
// ══════════════════════════════════════════════════
async function fetchProducts() {
  try {
    State.products = await api('/products');
  } catch (e) {
    console.error(e);
    State.products = [];
  }
  return State.products;
}

async function createProduct(data) {
  const p = await api('/products', { method: 'POST', body: JSON.stringify(data) });
  State.products.push(p);
  return p;
}

async function updateProduct(id, data) {
  const p = await api(`/products/${id}`, { method: 'PUT', body: JSON.stringify(data) });
  State.products = State.products.map(x => x.id === id ? p : x);
  return p;
}

async function deleteProduct(id) {
  await api(`/products/${id}`, { method: 'DELETE' });
  State.products = State.products.filter(x => x.id !== id);
}

// ══════════════════════════════════════════════════
//  CATEGORIES
// ══════════════════════════════════════════════════
async function fetchCategories() {
  try {
    State.categories = await api('/categories');
  } catch (e) {
    console.error(e);
    State.categories = [];
  }
  return State.categories;
}

async function createCategory(data) {
  const c = await api('/categories', { method: 'POST', body: JSON.stringify(data) });
  State.categories.push(c);
  return c;
}

async function updateCategory(id, data) {
  const c = await api(`/categories/${id}`, { method: 'PUT', body: JSON.stringify(data) });
  State.categories = State.categories.map(x => x.id === id ? c : x);
  return c;
}

async function deleteCategory(id) {
  await api(`/categories/${id}`, { method: 'DELETE' });
  State.categories = State.categories.filter(x => x.id !== id);
}

// ══════════════════════════════════════════════════
//  AUTH
// ══════════════════════════════════════════════════
async function loginUser(email, password) {
  return api('/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) });
}

async function registerUser(name, email, password) {
  return api('/auth/register', { method: 'POST', body: JSON.stringify({ name, email, password }) });
}

// ══════════════════════════════════════════════════
//  ORDERS
// ══════════════════════════════════════════════════
async function fetchOrders() {
  try {
    State.orders = (await api('/orders')) || [];
  } catch {
    State.orders = [];
  }
  return State.orders;
}

async function createOrder(items, total) {
  return api('/orders', {
    method: 'POST',
    body: JSON.stringify({ user_id: State.user?.id || 0, items, total }),
  });
}

// ══════════════════════════════════════════════════
//  CART (localStorage)
// ══════════════════════════════════════════════════
function saveCart() {
  localStorage.setItem('diyora_cart', JSON.stringify(State.cart));
  updateCartBadge();
}

function addToCart(product) {
  if (!product) return;
  const existing = State.cart.find(i => i.id === product.id);
  if (existing) existing.qty += 1;
  else State.cart.push({ ...product, qty: 1 });
  saveCart();
  showToast('✓ Savatchaga qo\'shildi!', 'success');
  renderCartItems();
}

function removeFromCart(id) {
  State.cart = State.cart.filter(i => i.id !== id);
  saveCart(); renderCartItems();
}

function updateQty(id, delta) {
  const item = State.cart.find(i => i.id === id);
  if (!item) return;
  item.qty += delta;
  if (item.qty <= 0) removeFromCart(id);
  else { saveCart(); renderCartItems(); }
}

const cartTotal = () => State.cart.reduce((s, i) => s + i.price * i.qty, 0);

function updateCartBadge() {
  const total = State.cart.reduce((s, i) => s + i.qty, 0);
  const badge = $('#cart-badge');
  badge.textContent = total;
  badge.classList.toggle('show', total > 0);
}

// ══════════════════════════════════════════════════
//  RENDER HELPERS
// ══════════════════════════════════════════════════
const $ = (sel) => document.querySelector(sel);
const $$ = (sel) => document.querySelectorAll(sel);

function imgOrEmoji(src, id, size = '5rem') {
  if (src && src.startsWith('http')) {
    return `<img src="${src}" alt="" style="width:100%;height:100%;object-fit:cover"
              onerror="this.outerHTML='<span style=font-size:${size}>${emojiFor(id)}</span>'">`;
  }
  return `<span style="font-size:${size}">${emojiFor(id)}</span>`;
}

function renderCategoryCard(cat, editable = false) {
  const count = State.products.filter(p => p.category_id === cat.id).length;
  return `
  <div class="category-card fade-in" data-id="${cat.id}">
    <div class="cat-img-wrap" onclick="filterByCategory(${cat.id})">${imgOrEmoji(cat.picture, cat.id, '2.2rem')}</div>
    <div class="cat-name" onclick="filterByCategory(${cat.id})">${cat.name}</div>
    <div class="cat-count">${count} mahsulot</div>
    ${editable ? `
    <div class="cat-actions">
      <button class="action-btn edit" onclick="event.stopPropagation();openEditCategory(${cat.id})">✏️ Tahrirlash</button>
      <button class="action-btn del"  onclick="event.stopPropagation();confirmDelete('category',${cat.id})">🗑 O'chirish</button>
    </div>` : ''}
  </div>`;
}

function renderProductCard(p, editable = false) {
  const cat = State.categories.find(c => c.id === p.category_id);
  return `
  <div class="product-card fade-in" data-id="${p.id}">
    <div class="product-img-wrap" onclick="openProductDetail(${p.id})">
      ${imgOrEmoji(p.picture, p.id)}
      <div class="product-overlay">
        <button class="btn-primary btn-sm" onclick="event.stopPropagation();addToCart(State.products.find(x=>x.id===${p.id}))">🛒 Savat</button>
        ${editable ? `<button class="btn-secondary btn-sm" onclick="event.stopPropagation();openEditProduct(${p.id})">✏️</button>` : ''}
      </div>
    </div>
    <div class="product-info">
      ${cat ? `<div class="product-category-tag">${cat.name}</div>` : ''}
      <div class="product-name" onclick="openProductDetail(${p.id})">${p.name}</div>
      <div class="product-desc">${p.description || ''}</div>
      <div class="product-footer">
        <div class="product-price">${fmt(p.price)}</div>
        <div style="display:flex;gap:.4rem;align-items:center">
          ${editable ? `<button class="action-btn del" onclick="confirmDelete('product',${p.id})" style="padding:.3rem .5rem">🗑</button>` : ''}
          <button class="product-add-btn" onclick="addToCart(State.products.find(x=>x.id===${p.id}))">+</button>
        </div>
      </div>
    </div>
  </div>`;
}

function renderCartItems() {
  const container = $('#cart-items');
  const footer    = $('#cart-footer');
  const empty     = $('#cart-empty');

  if (!State.cart.length) {
    empty.classList.remove('hidden');
    footer.style.display = 'none';
    container.innerHTML = '';
    container.appendChild(empty);
    return;
  }

  empty.classList.add('hidden');
  footer.style.display = 'block';
  container.innerHTML = State.cart.map(item => `
    <div class="cart-item">
      <div class="cart-item-img">${imgOrEmoji(item.picture, item.id, '1.8rem')}</div>
      <div class="cart-item-info">
        <div class="cart-item-name">${item.name}</div>
        <div class="cart-item-price">${fmt(item.price)}</div>
      </div>
      <div class="cart-item-qty">
        <button class="qty-btn" onclick="updateQty(${item.id},-1)">−</button>
        <span class="qty-num">${item.qty}</span>
        <button class="qty-btn" onclick="updateQty(${item.id},1)">+</button>
      </div>
      <button class="cart-item-remove" onclick="removeFromCart(${item.id})">✕</button>
    </div>
  `).join('');
  $('#cart-total-price').textContent = fmt(cartTotal());
}

// ══════════════════════════════════════════════════
//  PAGES
// ══════════════════════════════════════════════════
function navigate(page) {
  $$('.page').forEach(p => p.classList.remove('active'));
  $$('.nav-link').forEach(l => l.classList.remove('active'));
  $(`#page-${page}`).classList.add('active');
  document.querySelector(`[data-page="${page}"]`)?.classList.add('active');
  State.currentPage = page;
  window.scrollTo({ top: 0, behavior: 'smooth' });
  $('#nav-links').classList.remove('mobile-open');

  const pageLoaders = {
    home:       loadHomePage,
    categories: loadCategoriesPage,
    products:   loadProductsPage,
    orders:     loadOrdersPage,
  };
  pageLoaders[page]?.();
}

async function loadHomePage() {
  const [cats, prods] = await Promise.all([fetchCategories(), fetchProducts()]);
  animateCounter('stat-products', prods.length);
  animateCounter('stat-categories', cats.length);

  $('#home-categories-grid').innerHTML = cats.slice(0, 4).map(c => renderCategoryCard(c)).join('') || '<p style="color:var(--text-muted);text-align:center;grid-column:1/-1">Kategoriyalar yo\'q</p>';
  $('#home-products-grid').innerHTML   = prods.slice(0, 4).map(p => renderProductCard(p)).join('') || '<p style="color:var(--text-muted);text-align:center;grid-column:1/-1">Mahsulotlar yo\'q</p>';
}

async function loadCategoriesPage() {
  const cats = await fetchCategories();
  const grid = $('#all-categories-grid');

  const render = (list) => {
    grid.innerHTML = list.length
      ? list.map(c => renderCategoryCard(c, true)).join('')
      : `<div class="empty-state" style="grid-column:1/-1"><div class="empty-icon">🔍</div><h3>Topilmadi</h3></div>`;
  };
  render(cats);

  $('#category-search').oninput = (e) => {
    const q = e.target.value.toLowerCase();
    render(State.categories.filter(c => c.name.toLowerCase().includes(q)));
  };
}

async function loadProductsPage() {
  await Promise.all([fetchCategories(), fetchProducts()]);

  // Category filter options
  const cfEl = $('#category-filter');
  cfEl.innerHTML = '<option value="">Barcha kategoriyalar</option>' +
    State.categories.map(c => `<option value="${c.id}">${c.name}</option>`).join('');

  // Product form category options
  $('#p-category').innerHTML = '<option value="">Kategoriyani tanlang</option>' +
    State.categories.map(c => `<option value="${c.id}">${c.name}</option>`).join('');

  renderAllProducts();

  const doFilter = () => {
    const q     = $('#product-search').value.toLowerCase();
    const catId = parseInt($('#category-filter').value) || 0;
    const sort  = $('#sort-filter').value;

    let list = State.products.filter(p => {
      const matchName = p.name.toLowerCase().includes(q) || (p.description || '').toLowerCase().includes(q);
      const matchCat  = !catId || p.category_id === catId;
      return matchName && matchCat;
    });

    if (sort === 'price-asc')  list.sort((a,b) => a.price - b.price);
    if (sort === 'price-desc') list.sort((a,b) => b.price - a.price);
    if (sort === 'name')       list.sort((a,b) => a.name.localeCompare(b.name));

    renderAllProducts(list);
  };

  $('#product-search').oninput  = doFilter;
  $('#category-filter').onchange = doFilter;
  $('#sort-filter').onchange     = doFilter;
}

function renderAllProducts(list = State.products) {
  const grid  = $('#all-products-grid');
  const empty = $('#products-empty');
  if (!list.length) {
    grid.innerHTML = '';
    empty.classList.remove('hidden');
  } else {
    empty.classList.add('hidden');
    grid.innerHTML = list.map(p => renderProductCard(p, true)).join('');
  }
}

async function loadOrdersPage() {
  if (!State.user) {
    $('#orders-login-prompt').classList.remove('hidden');
    $('#orders-list').innerHTML = '';
    return;
  }
  $('#orders-login-prompt').classList.add('hidden');
  const orders = await fetchOrders();
  const labels = { pending: 'Kutilmoqda', delivered: 'Yetkazildi', cancelled: 'Bekor qilindi' };
  const list = $('#orders-list');

  if (!orders.length) {
    list.innerHTML = `<div class="empty-state"><div class="empty-icon">📦</div><h3>Hali buyurtma yo'q</h3></div>`;
    return;
  }
  list.innerHTML = orders.map(o => `
    <div class="order-card">
      <div class="order-header">
        <div class="order-id"># ${o.id}</div>
        <span class="order-status ${o.status || 'pending'}">${labels[o.status] || 'Kutilmoqda'}</span>
      </div>
      <div class="order-footer">
        <div class="order-date">📅 ${new Date(o.created_at).toLocaleDateString('uz-UZ')}</div>
        ${o.total ? `<div class="order-total">${fmt(o.total)}</div>` : ''}
      </div>
    </div>
  `).join('');
}

// ══════════════════════════════════════════════════
//  MODALS
// ══════════════════════════════════════════════════
function openModal(id)  { $(`#${id}`).classList.add('show');    document.body.style.overflow = 'hidden'; }
function closeModal(id) { $(`#${id}`).classList.remove('show'); document.body.style.overflow = '';       }

function openCartDrawer() {
  $('#cart-drawer').classList.add('open');
  $('#drawer-overlay').classList.add('show');
  document.body.style.overflow = 'hidden';
  renderCartItems();
}
function closeCartDrawer() {
  $('#cart-drawer').classList.remove('open');
  $('#drawer-overlay').classList.remove('show');
  document.body.style.overflow = '';
}

function openProductDetail(id) {
  const p   = State.products.find(x => x.id === id);
  const cat = State.categories.find(c => c.id === p?.category_id);
  if (!p) return;
  $('#detail-content').innerHTML = `
    <div class="detail-img">${imgOrEmoji(p.picture, p.id, '7rem')}</div>
    <div class="detail-info">
      ${cat ? `<div class="product-category-tag">${cat.name}</div>` : ''}
      <div class="detail-name">${p.name}</div>
      <div class="detail-price">${fmt(p.price)}</div>
      <div class="detail-desc">${p.description || 'Tavsif mavjud emas'}</div>
      <div class="detail-actions">
        <button class="btn-primary full-width"
          onclick="addToCart(State.products.find(x=>x.id===${p.id})); closeModal('detail-modal-overlay')">
          🛒 Savatchaga qo'shish
        </button>
        <button class="btn-secondary full-width" onclick="closeModal('detail-modal-overlay')">Ortga</button>
      </div>
    </div>`;
  openModal('detail-modal-overlay');
}

// Category CRUD
function openAddCategory() {
  $('#category-modal-title').textContent = "Kategoriya qo'shish";
  $('#c-name').value = '';  $('#c-picture').value = '';  $('#c-id').value = '';
  $('#category-form-submit').textContent = "Qo'shish";
  openModal('category-modal-overlay');
}
function openEditCategory(id) {
  const cat = State.categories.find(c => c.id === id);
  if (!cat) return;
  $('#category-modal-title').textContent = "Kategoriya tahrirlash";
  $('#c-name').value = cat.name;  $('#c-picture').value = cat.picture || '';  $('#c-id').value = cat.id;
  $('#category-form-submit').textContent = "Saqlash";
  openModal('category-modal-overlay');
}

// Product CRUD
function openAddProduct() {
  $('#product-modal-title').textContent = "Mahsulot qo'shish";
  ['p-name','p-price','p-desc','p-picture','p-id'].forEach(id => { $(`#${id}`).value = ''; });
  $('#p-category').value = '';
  $('#product-form-submit').textContent = "Qo'shish";
  openModal('product-modal-overlay');
}
function openEditProduct(id) {
  const p = State.products.find(x => x.id === id);
  if (!p) return;
  $('#product-modal-title').textContent = "Mahsulot tahrirlash";
  $('#p-name').value     = p.name;
  $('#p-price').value    = p.price;
  $('#p-desc').value     = p.description || '';
  $('#p-picture').value  = p.picture || '';
  $('#p-category').value = p.category_id || '';
  $('#p-id').value       = p.id;
  $('#product-form-submit').textContent = "Saqlash";
  openModal('product-modal-overlay');
}

// ── CONFIRM DELETE ───────────────────────────────
let _confirmCb = null;
function confirmDelete(type, id) {
  $('#confirm-title').textContent = type === 'product' ? 'Mahsulotni o\'chirish?' : 'Kategoriyani o\'chirish?';
  $('#confirm-msg').textContent   = 'Bu amal qaytarib bo\'lmaydi.';
  _confirmCb = async () => {
    try {
      if (type === 'product') {
        await deleteProduct(id);
        showToast('✓ Mahsulot o\'chirildi', 'success');
        if (State.currentPage === 'products') renderAllProducts();
        else if (State.currentPage === 'home') loadHomePage();
      } else {
        await deleteCategory(id);
        showToast('✓ Kategoriya o\'chirildi', 'success');
        if (State.currentPage === 'categories') loadCategoriesPage();
      }
    } catch (e) { showToast('❌ ' + e.message, 'error'); }
    closeModal('confirm-overlay');
  };
  openModal('confirm-overlay');
}

function filterByCategory(catId) {
  navigate('products');
  setTimeout(() => {
    $('#category-filter').value = catId;
    $('#category-filter').dispatchEvent(new Event('change'));
  }, 150);
}

// ── TOAST ────────────────────────────────────────
function showToast(msg, type = 'info') {
  const c = $('#toast-container');
  const t = document.createElement('div');
  t.className = `toast ${type}`;
  t.textContent = msg;
  c.appendChild(t);
  setTimeout(() => { t.classList.add('removing'); setTimeout(() => t.remove(), 300); }, 3000);
}

// ── AUTH UI ──────────────────────────────────────
function updateAuthUI() {
  const btn = $('#auth-btn');
  if (State.user) {
    btn.textContent = `👤 ${State.user.name}`;
    btn.classList.add('logged-in');
    btn.onclick = () => { if (confirm('Tizimdan chiqasizmi?')) logout(); };
  } else {
    btn.textContent = 'Kirish';
    btn.classList.remove('logged-in');
    btn.onclick = () => openModal('auth-modal-overlay');
  }
}

function logout() {
  State.user = null; State.token = null;
  localStorage.removeItem('diyora_user'); localStorage.removeItem('diyora_token');
  updateAuthUI();
  showToast('✓ Tizimdan chiqdingiz', 'info');
  navigate('home');
}

// ── COUNTER ANIMATION ────────────────────────────
function animateCounter(id, target, dur = 1200) {
  const el = $(`#${id}`); if (!el) return;
  const t0 = performance.now();
  const tick = (now) => {
    const p = Math.min((now - t0) / dur, 1);
    el.textContent = Math.round(target * (1 - Math.pow(1 - p, 3)));
    if (p < 1) requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
}

// ══════════════════════════════════════════════════
//  INIT
// ══════════════════════════════════════════════════
document.addEventListener('DOMContentLoaded', async () => {
  // Loader
  setTimeout(() => $('#loader').classList.add('hidden'), 2000);

  updateAuthUI();
  updateCartBadge();

  // Navbar scroll
  window.addEventListener('scroll', () =>
    $('#navbar').classList.toggle('scrolled', window.scrollY > 10));

  // Nav links
  $$('.nav-link').forEach(l => l.addEventListener('click', e => {
    e.preventDefault(); navigate(l.dataset.page);
  }));
  $('#nav-logo-link').addEventListener('click', e => { e.preventDefault(); navigate('home'); });
  $('#hamburger').addEventListener('click', () => $('#nav-links').classList.toggle('mobile-open'));

  // Cart
  $('#cart-btn').addEventListener('click', openCartDrawer);
  $('#close-cart').addEventListener('click', closeCartDrawer);
  $('#drawer-overlay').addEventListener('click', closeCartDrawer);
  $('#cart-shop-btn').addEventListener('click', () => { closeCartDrawer(); navigate('products'); });

  // Checkout
  $('#checkout-btn').addEventListener('click', async () => {
    if (!State.user) { closeCartDrawer(); openModal('auth-modal-overlay'); showToast('⚠ Avval tizimga kiring', 'info'); return; }
    try {
      await createOrder(State.cart, cartTotal());
      showToast('✅ Buyurtma muvaffaqiyatli yuborildi!', 'success');
      State.cart = []; saveCart(); renderCartItems(); closeCartDrawer(); navigate('orders');
    } catch (e) { showToast('❌ ' + e.message, 'error'); }
  });

  // Auth modal tabs
  $$('.modal-tab').forEach(tab => tab.addEventListener('click', () => {
    $$('.modal-tab').forEach(t => t.classList.remove('active'));
    tab.classList.add('active');
    const target = tab.dataset.tab;
    $('#login-form').classList.toggle('hidden', target !== 'login');
    $('#register-form').classList.toggle('hidden', target !== 'register');
  }));

  // Password toggle
  $$('.toggle-pass').forEach(btn => btn.addEventListener('click', () => {
    const inp = $(`#${btn.dataset.target}`);
    inp.type = inp.type === 'password' ? 'text' : 'password';
  }));

  // Login
  $('#login-form').addEventListener('submit', async e => {
    e.preventDefault();
    const email = $('#login-email').value, password = $('#login-password').value;
    const errEl = $('#login-error'), btn = $('#login-submit');
    btn.textContent = 'Kirish...'; btn.disabled = true; errEl.classList.add('hidden');
    try {
      const { token, user } = await loginUser(email, password);
      State.user = user; State.token = token;
      localStorage.setItem('diyora_user', JSON.stringify(user));
      localStorage.setItem('diyora_token', token);
      closeModal('auth-modal-overlay'); updateAuthUI();
      showToast(`✓ Xush kelibsiz, ${user.name}!`, 'success');
    } catch (err) {
      errEl.textContent = err.message; errEl.classList.remove('hidden');
    } finally { btn.textContent = 'Kirish'; btn.disabled = false; }
  });

  // Register
  $('#register-form').addEventListener('submit', async e => {
    e.preventDefault();
    const name = $('#reg-name').value, email = $('#reg-email').value, password = $('#reg-password').value;
    const errEl = $('#reg-error'), succEl = $('#reg-success'), btn = $('#reg-submit');
    btn.textContent = "Ro'yxatdan o'tilmoqda..."; btn.disabled = true;
    errEl.classList.add('hidden'); succEl.classList.add('hidden');
    try {
      const { token, user } = await registerUser(name, email, password);
      State.user = user; State.token = token;
      localStorage.setItem('diyora_user', JSON.stringify(user));
      localStorage.setItem('diyora_token', token);
      succEl.classList.remove('hidden');
      setTimeout(() => { closeModal('auth-modal-overlay'); updateAuthUI(); showToast(`✓ Xush kelibsiz, ${user.name}!`, 'success'); }, 1000);
    } catch (err) {
      errEl.textContent = err.message; errEl.classList.remove('hidden');
    } finally { btn.textContent = "Ro'yxatdan o'tish"; btn.disabled = false; }
  });

  // Modal close buttons
  const modalPairs = [
    ['auth-modal-close',     'auth-modal-overlay'],
    ['product-modal-close',  'product-modal-overlay'],
    ['category-modal-close', 'category-modal-overlay'],
    ['detail-modal-close',   'detail-modal-overlay'],
  ];
  modalPairs.forEach(([btnId, overlayId]) => {
    $(`#${btnId}`)?.addEventListener('click', () => closeModal(overlayId));
    $(`#${overlayId}`)?.addEventListener('click', e => { if (e.target === e.currentTarget) closeModal(overlayId); });
  });

  // Page buttons
  $('#hero-shop-btn').addEventListener('click', () => navigate('products'));
  $('#hero-cat-btn').addEventListener('click',  () => navigate('categories'));
  $('#view-all-btn').addEventListener('click',  () => navigate('products'));
  $('#add-category-btn').addEventListener('click', openAddCategory);
  $('#add-product-btn').addEventListener('click',  openAddProduct);
  $('#orders-login-btn')?.addEventListener('click', () => { navigate('home'); openModal('auth-modal-overlay'); });

  // Category form
  $('#category-form').addEventListener('submit', async e => {
    e.preventDefault();
    const id   = parseInt($('#c-id').value) || 0;
    const data = { name: $('#c-name').value, picture: $('#c-picture').value };
    try {
      if (id) { await updateCategory(id, data); showToast('✓ Kategoriya yangilandi', 'success'); }
      else    { await createCategory(data);      showToast("✓ Kategoriya qo'shildi", 'success'); }
      closeModal('category-modal-overlay');
      if (State.currentPage === 'categories') loadCategoriesPage();
      else if (State.currentPage === 'home')  loadHomePage();
    } catch (err) { showToast('❌ ' + err.message, 'error'); }
  });

  // Product form
  $('#product-form').addEventListener('submit', async e => {
    e.preventDefault();
    const id   = parseInt($('#p-id').value) || 0;
    const data = {
      name: $('#p-name').value,
      price: parseInt($('#p-price').value) || 0,
      description: $('#p-desc').value,
      picture: $('#p-picture').value,
      category_id: parseInt($('#p-category').value) || 0,
    };
    try {
      if (id) { await updateProduct(id, data); showToast('✓ Mahsulot yangilandi', 'success'); }
      else    { await createProduct(data);      showToast("✓ Mahsulot qo'shildi", 'success'); }
      closeModal('product-modal-overlay');
      if (State.currentPage === 'products') renderAllProducts();
      else if (State.currentPage === 'home') loadHomePage();
    } catch (err) { showToast('❌ ' + err.message, 'error'); }
  });

  // Confirm dialog
  $('#confirm-cancel').addEventListener('click', () => closeModal('confirm-overlay'));
  $('#confirm-ok').addEventListener('click', () => _confirmCb?.());
  $('#confirm-overlay').addEventListener('click', e => { if (e.target === e.currentTarget) closeModal('confirm-overlay'); });

  // ESC key
  document.addEventListener('keydown', e => {
    if (e.key !== 'Escape') return;
    closeCartDrawer();
    $$('.modal-overlay.show').forEach(m => { m.classList.remove('show'); document.body.style.overflow = ''; });
  });

  // ── START ─────────────────────────────────────
  await loadHomePage();
});
