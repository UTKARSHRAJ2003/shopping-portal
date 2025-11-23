import React, { useState } from "react";
import { login } from "../services/api";

export default function Login({ onLogin }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  async function submit(e) {
    e.preventDefault();
    try {
      const data = await login(username, password);
      onLogin(data);
    } catch (err) {
      window.alert("Invalid username/password");
    }
  }

  return (
    <div style={{ padding: 24 }}>
      <h2>Login</h2>
      <form onSubmit={submit}>
        <div>
          <input value={username} onChange={(e)=>setUsername(e.target.value)} placeholder="username" />
        </div>
        <div style={{ marginTop: 8 }}>
          <input type="password" value={password} onChange={(e)=>setPassword(e.target.value)} placeholder="password" />
        </div>
        <button style={{ marginTop: 12 }}>Login</button>
      </form>
    </div>
  );
}
