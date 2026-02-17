import React from "react";

// Путь к заглушке
import plugGif from "../../assets/plug.gif";

export default function Game() {
  return (
    <div className="game-container">
      <h2>Игра</h2>
      <div className="loading-placeholder">
        <img src={plugGif} alt="Загрузка..." />  {/* Анимированная гифка */}
        <p>В разработке...</p>
      </div>
    </div>
  );
}
