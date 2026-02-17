import React, { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";

function deriveTgName(fallback = "") {
  const u = window.Telegram?.WebApp?.initDataUnsafe?.user;
  if (u && u.username) return u.username.replace(/^@/, "");
  return `${u.first_name || ""} ${u.last_name || ""}`.trim() || fallback;
}

export default function Register() {
  const navigate = useNavigate();
  const loc = useLocation();

  const [vkLink, setVkLink] = useState("");
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [tgId, setTgId] = useState(null);
  const [tgName, setTgName] = useState("");
  const [loading, setLoading] = useState(false);
  const [err, setErr] = useState("");

  useEffect(() => {
    const tgUser = loc.state?.tgUser || window.Telegram?.WebApp?.initDataUnsafe?.user;

    if (tgUser?.tg_id || tgUser?.TGID) {
      setTgId(tgUser.tg_id || tgUser.TGID);
      setTgName(deriveTgName(tgUser.username || ""));
      setFirstName(tgUser.first_name || "");
      setLastName(tgUser.last_name || "");
    }
  }, [loc.state]);

  const onSubmit = async (e) => {
    e.preventDefault();
    setErr("");

    if (!tgId || !firstName || !lastName) {
      setErr("Не все данные заполнены.");
      return;
    }

    try {
      setLoading(true);
      const normalizedTgName = deriveTgName(tgName);
      const body = {
        tg_id: Number(tgId),
        tg_name: normalizedTgName,
        first_name: firstName.trim(),
        last_name: lastName.trim(),
        vk_url: vkLink.trim() || null,
      };

      const res = await fetch(`/api/students`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
      });

      if (!res.ok) throw new Error("Ошибка регистрации");

      navigate("/", { replace: true });
    } catch (e) {
      setErr(e.message || "Ошибка регистрации");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="register-page">
      <div className="register-box">
        <h2>Регистрация</h2>
        <p className="register-subtitle">Укажите ваше имя, фамилию и ссылку на профиль VK</p>

        {err && <div className="register-error">{err}</div>}

        <form onSubmit={onSubmit} className="register-form">
          <label htmlFor="firstName">Введите ваше имя:</label>
          <input
            id="firstName"
            type="text"
            placeholder="Ваше имя"
            value={firstName}
            onChange={(e) => setFirstName(e.target.value)}
            required
          />

          <label htmlFor="lastName">Введите вашу фамилию:</label>
          <input
            id="lastName"
            type="text"
            placeholder="Ваша фамилия"
            value={lastName}
            onChange={(e) => setLastName(e.target.value)}
            required
          />

          <label htmlFor="vkLink">Ссылка на профиль VK:</label>
          <input
            id="vkLink"
            type="url"
            inputMode="url"
            placeholder="https://vk.com/..."
            value={vkLink}
            onChange={(e) => setVkLink(e.target.value)}
          />

          {tgName && <p className="register-tgname">Telegram: <b>{tgName}</b></p>}

          <button type="submit" className="register-btn" disabled={loading || !tgId}>
            {loading ? "Отправляем..." : "Зарегистрироваться"}
          </button>
        </form>
      </div>
    </div>
  );
}
