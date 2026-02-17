import React from "react";

export default function Button({ onClick, disabled, children }) {
  return (
    <button
      className="btn"
      onClick={onClick}
      disabled={disabled}
      aria-busy={disabled}
    >
      {children}
    </button>
  );
}
