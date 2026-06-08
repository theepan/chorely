import {
  createContext,
  useCallback,
  useContext,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Coin } from "./components";

const ToastCtx = createContext<(msg: string) => void>(() => {});

/** useToast returns a flash(msg) function that shows a transient pill. */
export function useToast() {
  return useContext(ToastCtx);
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toast, setToast] = useState<string | null>(null);
  const timer = useRef<number | undefined>(undefined);

  const flash = useCallback((msg: string) => {
    setToast(msg);
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setToast(null), 2600);
  }, []);

  return (
    <ToastCtx.Provider value={flash}>
      {children}
      {toast && (
        <div
          className="fade-up"
          role="status"
          style={{
            position: "fixed",
            bottom: 24,
            left: "50%",
            transform: "translateX(-50%)",
            background: "var(--ink)",
            color: "white",
            fontWeight: 800,
            fontSize: 13.5,
            padding: "11px 18px",
            maxWidth: "90%",
            borderRadius: 999,
            boxShadow: "var(--sh-lg)",
            zIndex: 100,
            display: "flex",
            alignItems: "center",
            gap: 9,
            textAlign: "center",
          }}
        >
          <Coin size={18} /> {toast}
        </div>
      )}
    </ToastCtx.Provider>
  );
}
