import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { SWRConfig } from "swr";
import { Toaster } from "react-hot-toast";
import "./index.css";
import App from "./App.tsx";
import MeteorsBackground from "./components/MeteorsBackground.tsx";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <SWRConfig value={{ revalidateOnFocus: false, shouldRetryOnError: false }}>
      <div className="relative h-screen w-full overflow-hidden outline dark:bg-black">
        <MeteorsBackground />
        <App />
        <Toaster
          position="top-right"
          toastOptions={{
            duration: 3000,
            style: {
              background: "oklch(0.205 0 0 / 95%)",
              color: "oklch(0.985 0 0)",
              border: "1px solid oklch(1 0 0 / 10%)",
            },
            success: { iconTheme: { primary: "#fff", secondary: "#000" } },
          }}
        />
      </div>
    </SWRConfig>
  </StrictMode>,
);
