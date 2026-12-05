import { createEffect } from "solid-js";
import { useLocale } from "./i18n";
import { Router } from "./routes";
import { SiteFooter } from "./components/legal";
import "./style.css";

function Language() {
  const { lang } = useLocale();
  createEffect(lang, (value) => {
    document.documentElement.lang = value;
  });
  return null;
}

export default function App() {
  return (
    <Router>
      {(route) => (
        <>
          <Language />
          {route.children}
          <SiteFooter />
        </>
      )}
    </Router>
  );
}
