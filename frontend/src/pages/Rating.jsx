import React, { useEffect, useState } from "react";
import { safeImg } from "../lib/url.js";

export default function Rating() {
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState("");

  const fetchLeaderboard = async () => {
    try {
      setLoading(true);
      setErr("");

      const res = await fetch("/api/leaderboard", {
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      });

      if (!res.ok) {
        const txt = await res.text().catch(() => "");
        throw new Error(txt || `HTTP ${res.status}`);
      }

      const data = await res.json();
      const mappedItems = data.map((u, idx) => ({
        id: u.tg_id ?? u.TGID ?? u.id ?? idx + 1,
        name: `${u.first_name || ""} ${u.last_name || ""}`.trim() || "Пользователь",
        score: u.balance ?? u.Balance ?? 0,
        avatar: u.profile_img ?? u.ProfileImg ?? "",
        vk: u.vk_url ?? u.VkURL ?? "",
      }));

      setItems(mappedItems);
    } catch (e) {
      setErr(e.message || "Не удалось загрузить рейтинг");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchLeaderboard();
  }, []);

  if (loading) {
    return (
      <div className="page">
        <div className="rating-title">Рейтинг</div>
        <div className="card">Загрузка…</div>
      </div>
    );
  }

  if (err) {
    return (
      <div className="page">
        <div className="rating-title">Рейтинг</div>
        <div className="auth-msg auth-msg--error" style={{ marginBottom: 12 }}>
          {err}
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <div className="rating-title">Рейтинг</div>
      <div className="leader-list">
        {items.map((u, i) => (
          <div key={u.id} className={`leader-item ${i === 0 ? "leader-top" : ""}`}>
            <div className="leader-rank">#{i + 1}</div>
            <img
              className="leader-avatar"
              src={safeImg(u.avatar)}
              alt={u.name}
              style={{ width: "30px", height: "30px", borderRadius: "50%" }} // Устанавливаем фиксированный размер 30x30
            />
            <div>
              <div className="leader-name">{u.name}</div>
              <div className="leader-meta">{u.vk || "vk.com/"}</div>
            </div>
            <div className="leader-score">{u.score}</div>
            <div className="dot-purple" />
          </div>
        ))}
      </div>
    </div>
  );
}
