import { Link, useLocation } from "react-router-dom";

import icNews from "../../assets/tab-news.svg";
import icGame from "../../assets/tab-game.svg";
import icRating from "../../assets/tab-rating.svg";
import icShop from "../../assets/tab-shop.svg";
import icProfile from "../../assets/tab-profile.svg";

const TABS = [
  { to: "/", icon: icProfile, label: "Профиль" },
  { to: "/game", icon: icGame, label: "Игра" },
  { to: "/rating", icon: icRating, label: "Рейтинг" },
  { to: "/shop", icon: icShop, label: "Магазин" },
  { to: "/news", icon: icNews, label: "Новости" },
];

function TabItem({ to, icon, label, active }) {
  return (
    <Link
      to={to}
      className={`tab-item ${active ? "tab-active" : ""}`}
      aria-label={label}
    >
      <img className="tab-icon" src={icon} alt="" />
    </Link>
  );
}

export default function TabBar() {
  const { pathname } = useLocation();

  return (
    <div className="tabbar">
      <nav>
        {TABS.map((tab) => (
          <TabItem
            key={tab.to}
            {...tab}
            active={pathname === tab.to}
          />
        ))}
      </nav>
    </div>
  );
}
