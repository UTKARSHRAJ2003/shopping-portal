import React, { useEffect, useState } from "react";
import { getItems, addToCart, getCarts, createOrder, getOrders } from "../services/api";

export default function ItemsList({ token, onLogout }) {
  const [items, setItems] = useState([]);
  const [cartId, setCartId] = useState(null);

  useEffect(() => {
    load();
  }, []);

  async function load() {
    const data = await getItems();
    setItems(data);
  }

  async function add(item) {
    const res = await addToCart(token, item.id, 1);
    setCartId(res.cart_id);
    window.alert("Added to cart");
  }

  async function checkout() {
    await createOrder(token, cartId);
    window.alert("Order placed");
  }

  async function showCart() {
    const carts = await getCarts(token);
    window.alert(JSON.stringify(carts));
  }

  async function showOrders() {
    const orders = await getOrders(token);
    window.alert(JSON.stringify(orders));
  }

  return (
    <div style={{ padding: 20 }}>
      <button onClick={checkout}>Checkout</button>
      <button onClick={showCart} style={{ marginLeft: 6 }}>Cart</button>
      <button onClick={showOrders} style={{ marginLeft: 6 }}>Orders</button>
      <button onClick={onLogout} style={{ marginLeft: 6 }}>Logout</button>

      <h3>Items</h3>
      <ul>
        {items.map(it => (
          <li key={it.id}>
            <b>{it.name}</b> — ₹{it.price}
            <button onClick={() => add(it)} style={{ marginLeft: 6 }}>Add</button>
          </li>
        ))}
      </ul>
    </div>
  );
}
