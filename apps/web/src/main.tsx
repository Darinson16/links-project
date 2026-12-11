import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { SWRConfig } from "swr";
import "./index.css";
import App from "./App.tsx";
import MeteorsBackground from "./components/MeteorsBackground.tsx";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <SWRConfig value={{ revalidateOnFocus: false, shouldRetryOnError: false }}>
      <div className="relative h-screen w-full overflow-hidden outline dark:bg-black">
        <MeteorsBackground />
        <App />
      </div>
    </SWRConfig>
  </StrictMode>,
);
