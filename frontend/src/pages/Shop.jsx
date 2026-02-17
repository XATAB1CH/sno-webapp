import React, { useEffect, useState } from "react";
import { useUser } from "../state/UserContext.jsx"; // Подключаем контекст пользователя

export default function Shop() {
  const { user, refresh } = useUser(); // Получаем данные о пользователе
  const [items, setItems] = useState([]); // Состояние для товаров
  const [loading, setLoading] = useState(true); // Состояние загрузки
  const [err, setErr] = useState(""); // Сообщения об ошибках
  const [success, setSuccess] = useState(""); // Сообщения об успехе покупки

  const tgID = user?.tg_id; // Получаем tg_id пользователя из контекста
  const balance = user?.balance || 0; // Получаем баланс пользователя из контекста

  // Функция для загрузки товаров
  const loadItems = async () => {
    try {
      setLoading(true);
      setErr("");

      const res = await fetch("/api/products", {
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      });

      if (!res.ok) {
        const errorText = await res.text();
        console.error("Ошибка сервера:", errorText);  // Вывод ошибки в консоль
        throw new Error(errorText || `HTTP ${res.status}`);
      }

      const data = await res.json();
      const mappedItems = data.map((p) => ({
        id: p.product_id ?? p.ProductID ?? p.id,
        name: p.name ?? p.Name,
        price: p.price ?? p.Price,
        img_url: p.img_url ?? p.ImgURL ?? p.image,
      }));

      setItems(mappedItems);
    } catch (e) {
      setErr(e.message || "Не удалось загрузить товары");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadItems();
  }, []); // Загружаем товары при монтировании компонента

  // Функция для обработки покупки
  const handleBuy = async (productId, price) => {
    if (balance < price) {
      setErr("Недостаточно средств!");
      setSuccess("");
      return;
    }

    try {
      const res = await fetch("/api/create-order", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "tg-id": tgID || "", // Добавляем tg_id в заголовок
        },
        body: JSON.stringify({
          product_id: productId,
          amount: price,
        }),
        credentials: "include", // Для отправки cookies, если нужно
      });

      const data = await res.json(); // Получаем ответ от сервера

      if (res.ok) {
        refresh(); // Обновляем баланс с помощью refresh()
        setErr("");
        setSuccess("Покупка успешна!");
      } else {
        setErr(data.error || "Что-то пошло не так");
        setSuccess("");
      }
    } catch (e) {
      setErr("Ошибка при покупке");
      setSuccess("");
    }
  };

  // Отображение при загрузке
  if (loading) {
    return (
      <div className="page">
        <div className="shop-title">Магазин</div>
        <div className="card">Загрузка…</div>
      </div>
    );
  }

  // Отображение ошибок
  if (err) {
    return (
      <div className="page">
        <div className="shop-title">Магазин</div>
        <div className="auth-msg auth-msg--error" style={{ marginBottom: 12 }}>
          {err}
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <div className="shop-title">Магазин</div>

      {/* Выводим сообщение об ошибке или успехе */}
      {success && <div className="success">{success}</div>}

      <div className="shop-grid">
        {items.map((p) => (
          <div key={p.id} className="product-card">
            <div className="product-thumb">
              {p.img_url ? (
                <img src={p.img_url} alt={p.name || "Товар"} />
              ) : (
                <span className="muted" style={{ fontSize: 12 }}>
                  без изображения
                </span>
              )}
            </div>

            <div className="product-title">{p.name || "Без названия"}</div>

            <div className="product-row">
              <div className="price-wrap">
                <span className="dot-purple" />
                <span className="price">{p.price ?? 0}</span>
              </div>

              <button
                className="pill"
                type="button"
                onClick={() => handleBuy(p.id, p.price)}
              >
                Купить
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
