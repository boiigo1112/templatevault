// TemplateVault Shared Navbar
const TV_API_BASE = '/api';

function tvGetToken() { return localStorage.getItem('tv_token'); }
function tvGetUser() { try { return JSON.parse(localStorage.getItem('tv_user')); } catch { return null; } }
function tvLogout() { localStorage.removeItem('tv_token'); localStorage.removeItem('tv_user'); location.href = '/'; }

function tvShowToast(msg, type) {
  let t = document.getElementById('toast');
  if (!t) {
    t = document.createElement('div');
    t.id = 'toast';
    t.style.cssText = 'position:fixed;top:24px;right:24px;padding:16px 24px;border-radius:8px;color:#fff;font-weight:500;z-index:10000;transform:translateX(150%);transition:transform 0.4s;backdrop-filter:blur(12px);border:1px solid rgba(255,255,255,0.1);';
    document.body.appendChild(t);
  }
  t.textContent = msg;
  t.style.background = type === 'success' ? 'rgba(34,197,94,0.9)' : 'rgba(239,68,68,0.9)';
  t.style.transform = 'translateX(0)';
  setTimeout(() => { t.style.transform = 'translateX(150%)'; }, 4000);
}

function tvToggleUserMenu() {
  const d = document.getElementById('tvUserDropdown');
  if (d) d.classList.toggle('show');
}

document.addEventListener('click', e => {
  const d = document.getElementById('tvUserDropdown');
  if (d && !e.target.closest('.tv-user-menu')) d.classList.remove('show');
});

function tvInitNav() {
  const user = tvGetUser();
  const navLinks = document.getElementById('navLinks');
  if (!navLinks) return;

  if (user) {
    let html = '<a href="/dashboard.html" class="nav-link">Dashboard</a>';
    html += '<a href="/cart.html" class="nav-link">Cart</a>';
    html += '<div class="tv-user-menu" style="position:relative">';
    html += '<button class="user-btn" onclick="tvToggleUserMenu()" style="padding:8px 16px;border-radius:8px;border:1px solid rgba(255,255,255,0.06);background:rgba(255,255,255,0.04);color:#F8FAFC;font-family:inherit;font-size:0.9375rem;font-weight:500;cursor:pointer;display:flex;align-items:center;gap:8px">';
    html += '<div style="width:28px;height:28px;border-radius:50%;background:linear-gradient(135deg,#DC2626,#991B1B);display:flex;align-items:center;justify-content:center;font-size:0.75rem;font-weight:700;color:#fff">' + (user.display_name || user.username).charAt(0).toUpperCase() + '</div>';
    html += '<span>' + (user.display_name || user.username) + '</span>';
    html += '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="m6 9 6 6 6-6"/></svg></button>';
    html += '<div id="tvUserDropdown" style="position:absolute;top:52px;right:0;background:#111827;border:1px solid rgba(255,255,255,0.06);border-radius:12px;padding:8px;min-width:200px;display:none;backdrop-filter:blur(20px);box-shadow:0 25px 50px -12px rgba(0,0,0,0.5);z-index:10001">';
    html += '<a href="/dashboard.html" style="display:flex;align-items:center;gap:10px;padding:10px 14px;border-radius:8px;color:#94A3B8;text-decoration:none;font-size:0.875rem"><span>&#127968;</span> Dashboard</a>';
    html += '<a href="/profile.html" style="display:flex;align-items:center;gap:10px;padding:10px 14px;border-radius:8px;color:#94A3B8;text-decoration:none;font-size:0.875rem"><span>&#128100;</span> Profile</a>';
    html += '<a href="/orders.html" style="display:flex;align-items:center;gap:10px;padding:10px 14px;border-radius:8px;color:#94A3B8;text-decoration:none;font-size:0.875rem"><span>&#128230;</span> My Orders</a>';
    html += '<a href="/settings.html" style="display:flex;align-items:center;gap:10px;padding:10px 14px;border-radius:8px;color:#94A3B8;text-decoration:none;font-size:0.875rem"><span>&#9881;</span> Settings</a>';
    if (user.role === 'admin') {
      html += '<div style="height:1px;background:rgba(255,255,255,0.06);margin:6px 0"></div>';
      html += '<a href="/admin.html" style="display:flex;align-items:center;gap:10px;padding:10px 14px;border-radius:8px;color:#94A3B8;text-decoration:none;font-size:0.875rem"><span>&#128736;</span> Admin Panel</a>';
    }
    html += '<div style="height:1px;background:rgba(255,255,255,0.06);margin:6px 0"></div>';
    html += '<a href="#" onclick="tvLogout();return false" style="display:flex;align-items:center;gap:10px;padding:10px 14px;border-radius:8px;color:#94A3B8;text-decoration:none;font-size:0.875rem"><span>&#128682;</span> Sign Out</a>';
    html += '</div></div>';
    navLinks.innerHTML = html;
  } else {
    let html = '<a href="/" class="nav-link">Home</a>';
    html += '<a href="/login.html" class="nav-link">Login</a>';
    html += '<a href="/register.html" class="nav-cta" style="padding:10px 20px;border-radius:8px;background:linear-gradient(135deg,#DC2626,#B91C1C);color:#fff;text-decoration:none;font-size:0.9375rem;font-weight:600">Get Started</a>';
    navLinks.innerHTML = html;
  }
}

// Auto-init on DOM ready
if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', tvInitNav);
} else {
  tvInitNav();
}
