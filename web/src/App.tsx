import { createEffect } from "solid-js";
import { useLocation } from "@solidjs/router";
import { useLocale } from "./i18n";
import { Router } from "./routes";
import { SiteFooter } from "./components/legal";
import "./style.css";

function PageHead() {
  const location = useLocation();
  const { lang, t } = useLocale();
  const pagePath = () => {
    const path = location.pathname.replace(/\/+$/, "") || "/";
    if (path === "/giveaways") return "/";
    if (path === "/en/giveaways") return "/en";
    return path;
  };
  const initialPath = pagePath();
  const initialTitle = document.title;
  const metadata = document.head.querySelectorAll("[data-page-seo]");
  let currentPath = initialPath;
  createEffect(pagePath, (pathname) => {
    document.documentElement.lang = lang();
    if (pathname === currentPath) return;
    currentPath = pathname;
    const onInitialPage = pathname === initialPath;
    document.title = onInitialPage ? initialTitle : t("brand");
    for (const node of metadata) {
      if (onInitialPage) document.head.append(node);
      else node.remove();
    }
  });
  return null;
}

export default function App() {
  return (
    <Router>
      {(route) => (
        <>
          <PageHead />
          {route.children}
          <SiteFooter />
        </>
      )}
    </Router>
  );
}
