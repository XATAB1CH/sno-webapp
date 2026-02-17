import React, { useState, useEffect } from "react";
import { useUser } from "../state/UserContext.jsx";
import { useNavigate } from "react-router-dom";
import { safeExternalHref, safeImg } from "../lib/url.js";

export default function Profile() {
  const { user } = useUser();  // Получаем данные пользователя
  const navigate = useNavigate();

  const [me] = useState({
    avatar: "/assets/avatar.png",  // Заглушка по умолчанию
  });

  // Получаем ссылку на VK
  const vkLink = user?.vk_url || safeExternalHref(user?.username); // Обработка ссылки на VK

  // Получаем данные пользователя
  const { first_name, last_name, balance, total_balance, profile_img } = user || {};

  // Логика для получения аватара
  const avatar = profile_img ? safeImg(profile_img) : me.avatar;

  // Состояние для купленных товаров
  const [purchasedItems, setPurchasedItems] = useState([]);
  const [loadingPurchases, setLoadingPurchases] = useState(true);
  const [purchaseError, setPurchaseError] = useState("");

  // Функция для загрузки купленных товаров
  const loadPurchasedItems = async () => {
    try {
      setLoadingPurchases(true);
      setPurchaseError("");

      const res = await fetch("/api/get-purchased-items", {
        credentials: "include",
        headers: { "Content-Type": "application/json", "tg-id": user?.tg_id },
      });

      if (!res.ok) {
        const errorText = await res.text();
        setPurchaseError(errorText || `HTTP ${res.status}`);
        return;
      }

      const data = await res.json();
      setPurchasedItems(data);
    } catch (e) {
      setPurchaseError(e.message || "Не удалось загрузить купленные товары");
    } finally {
      setLoadingPurchases(false);
    }
  };

  // Загружаем купленные товары сразу после получения данных о пользователе
  useEffect(() => {
    if (user) {
      loadPurchasedItems();  // Загружаем товары сразу после получения данных о пользователе
    }
  }, [user]);  // Следим за изменениями состояния user

  // Обработчик перехода в магазин
  const handleShopRedirect = () => navigate("/shop");

  // Обработчик перехода к администратору
  const handleAskAdmin = () => {
    // Переход по ссылке на Telegram-канал
    window.open("https://t.me/rgung_sno_admin_bot", "_blank");
  };

  return (
    <div className="page">
      <div className="card">
        {/* Аватар + имя + VK */}
        <div className="profile-top">
          <img
            className="avatar"
            src={avatar}  // Используем аватар из данных пользователя или заглушку
            alt="avatar"
            style={{ width: "100px", height: "100px", borderRadius: "12px" }}  // Устанавливаем фиксированный размер
          />
          <div style={{ flex: 1 }}>
            <div className="profile-name">{first_name} {last_name}</div>
            {vkLink ? (
              <a className="profile-vk" href={vkLink} target="_blank" rel="noopener noreferrer">VK</a>
            ) : (
              <span className="vk-link">{vkLink}</span>
            )}
          </div>
        </div>

        {/* Баланс и накопления */}
        <div className="balance-card">
          <div className="balance-value">
            {balance} <span className="badge-dot" />
          </div>
          <div className="balance-row">
            <div className="balance-col">
              <span className="muted">Заглушка</span>
              <div style={{ fontWeight: 700 }}>число</div>
            </div>
            <div className="balance-col">
              <span className="muted">Накоплено</span>
              <div style={{ fontWeight: 700 }}>{total_balance}</div>
            </div>
          </div>

          <div style={{ marginTop: 14 }}>
            <button className="btn" onClick={handleShopRedirect}>
              Обменять снобели
            </button>
          </div>
        </div>
      </div>

      {/* Панель "Купленное" */}
      <div className="purchased-items">
        <h3>Купленное</h3>
        {loadingPurchases ? (
          <div>Загрузка...</div>
        ) : purchaseError ? (
          <div>{purchaseError}</div>
        ) : (
          <ul>
            {purchasedItems.length === 0 ? (
              <li>Нет купленных товаров</li>
            ) : (
              purchasedItems.map((item, index) => (
                <li key={index}>
                  {item.product_name} - {new Date(item.created_at).toLocaleString()}
                </li>
              ))
            )}
          </ul>
        )}
      </div>

      {/* Кнопка "Спросить у админа" */}
      <div style={{ marginTop: '20px' }}>
        <button className="btn" onClick={handleAskAdmin}>
          Спросить у админа
        </button>
      </div>
    </div>
  );
}
