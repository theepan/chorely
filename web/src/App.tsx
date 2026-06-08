import {
  BrowserRouter,
  Routes,
  Route,
  Navigate,
  useParams,
} from "react-router-dom";
import { ChildApp } from "./ChildApp";
import { ParentApp } from "./ParentApp";
import { ToastProvider } from "./Toast";

const VALID_SLUGS = new Set(["sam", "alex"]);

function ChildRoute() {
  const { slug = "" } = useParams();
  if (!VALID_SLUGS.has(slug)) return <Navigate to="/sam" replace />;
  return <ChildApp slug={slug} />;
}

export default function App() {
  return (
    <BrowserRouter>
      <ToastProvider>
        <div className="app-shell">
          <div className="app-surface">
            <Routes>
              <Route path="/" element={<Navigate to="/sam" replace />} />
              <Route path="/parent" element={<ParentApp />} />
              <Route path="/:slug" element={<ChildRoute />} />
              <Route path="*" element={<Navigate to="/sam" replace />} />
            </Routes>
          </div>
        </div>
      </ToastProvider>
    </BrowserRouter>
  );
}
