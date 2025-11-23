const API = "http://localhost:8080";

export async function login(username, password) {
  const res = await fetch(`${API}/users/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password })
  });
  if (!res.ok) throw new Error("Invalid login");
  return res.json();
}

export async function getItems() {
  return (await fetch(`${API}/items`)).json();
}

export async function addToCart(token, item_id, quantity) {
  const res = await fetch(`${API}/carts`, {
    method: "POST",
    headers: { "Content-Type": "application/json", Authorization: token },
    body: JSON.stringify({ item_id, quantity })
  });
  return res.json();
}

export async function getCarts(token) {
  const res = await fetch(`${API}/carts`, { headers: { Authorization: token } });
  return res.json();
}

export async function createOrder(token, cart_id) {
  const res = await fetch(`${API}/orders`, {
    method: "POST",
    headers: { "Content-Type": "application/json", Authorization: token },
    body: JSON.stringify({ cart_id })
  });
  return res.json();
}

export async function getOrders(token) {
  const res = await fetch(`${API}/orders`, { headers: { Authorization: token } });
  return res.json();
}
