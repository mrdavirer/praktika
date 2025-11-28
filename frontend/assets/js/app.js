const API = '/api';

async function apiFetch(path, opts={}){
  const token = localStorage.getItem('token')
  opts.headers = opts.headers || {}
  if(token) opts.headers['Authorization'] = 'Bearer '+token
  opts.headers['Content-Type'] = 'application/json'
  const res = await fetch(API+path, opts)
  if(res.status===401) {
    localStorage.removeItem('token')
    window.location = '/index.html'
    return
  }
  return res.json().catch(()=>({}))
}

// Login form
const loginForm = document.getElementById('loginForm')
if(loginForm){
  loginForm.addEventListener('submit', async (e)=>{
    e.preventDefault()
    const email = document.getElementById('email').value
    const password = document.getElementById('password').value
    const r = await apiFetch('/auth/login', {method:'POST', body: JSON.stringify({email,password})})
    if(r.token){
      localStorage.setItem('token', r.token)
      window.location = '/dashboard.html'
    } else {
      document.getElementById('error').innerText = r.error || 'Login failed'
    }
  })
}

// Simple pages: list products
if(window.location.pathname.endsWith('products.html')){
  (async ()=>{
    const r = await apiFetch('/products')
    const el = document.getElementById('productsList')
    if(r.items){
      el.innerHTML = '<ul class="list-group">'+r.items.map(p=>`<li class="list-group-item">${p.sku} — ${p.name} <small>${p.unit||''}</small></li>`).join('')+'</ul>'
    } else {
      el.innerText = r.error || 'Error'
    }
  })()
}

// Orders list
if(window.location.pathname.endsWith('orders.html')){
  (async ()=>{
    const r = await apiFetch('/orders')
    const el = document.getElementById('ordersList')
    if(r.items){
      el.innerHTML = '<ul class="list-group">'+r.items.map(o=>`<li class="list-group-item">Order #${o.id} — ${o.status} — ${o.items.length} items</li>`).join('')+'</ul>'
    } else {
      el.innerText = r.error || 'Error'
    }
  })()
}

// Logout
const lb = document.getElementById('logoutBtn')
if(lb) lb.onclick = ()=>{ localStorage.removeItem('token'); window.location='/index.html' }
