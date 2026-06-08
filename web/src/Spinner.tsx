import type { CSSProperties } from "react";

/** Minimal centered loading state used while data fetches. */
export function Spinner({ label }: { label?: string }) {
  return (
    <div
      style={{
        minHeight: 240,
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "center",
        gap: 14,
        color: "var(--muted)",
        fontWeight: 800,
      }}
    >
      <span style={spin} />
      {label && <span style={{ fontSize: 14 }}>{label}</span>}
    </div>
  );
}

const spin: CSSProperties = {
  width: 34,
  height: 34,
  borderRadius: "50%",
  border: "3.5px solid var(--line)",
  borderTopColor: "var(--accent, var(--ink))",
  animation: "spin .8s linear infinite",
};

// keyframes injected once
const styleId = "chorely-spinner-kf";
if (typeof document !== "undefined" && !document.getElementById(styleId)) {
  const s = document.createElement("style");
  s.id = styleId;
  s.textContent = "@keyframes spin{to{transform:rotate(360deg)}}";
  document.head.appendChild(s);
}
