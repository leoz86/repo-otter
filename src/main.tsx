import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./app/App";
import { RepoService } from "./mygo";
import "./style.css";

// README Markdown and any future in-app anchors must not navigate the app's
// web view. Web links always go through the native system-browser bridge.
document.addEventListener("click", (event) => {
  if (event.defaultPrevented || event.button !== 0) return;
  if (!(event.target instanceof Element)) return;
  const anchor = event.target.closest("a[href]");
  if (!(anchor instanceof HTMLAnchorElement)) return;
  const href = anchor.getAttribute("href");
  if (!href || href.startsWith("#")) return;

  event.preventDefault();
  try {
    const url = new URL(href, window.location.href);
    if (url.protocol === "http:" || url.protocol === "https:") {
      void RepoService.openExternal(url.href).catch((error: unknown) => {
        console.error("Failed to open link in the system browser", error);
      });
    }
  } catch (error) {
    console.error("Invalid link in app content", error);
  }
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
