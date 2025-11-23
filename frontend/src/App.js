import React, { useState } from "react";
import Login from "./components/Login";
import ItemsList from "./components/ItemsList";

export default function App() {
  const [auth, setAuth] = useState({
    token: localStorage.getItem("token") || null,
    userId: localStorage.getItem("user_id") || null,
  });

  const handleLogin = (data) => {
    localStorage.setItem("token", data.token);
    localStorage.setItem("user_id", data.user_id);
    setAuth({ token: data.token, userId: data.user_id });
  };

  const handleLogout = () => {
    localStorage.removeItem("token");
    localStorage.removeItem("user_id");
    setAuth({ token: null, userId: null });
  };

  return auth.token ? (
    <ItemsList token={auth.token} onLogout={handleLogout} />
  ) : (
    <Login onLogin={handleLogin} />
  );
}
