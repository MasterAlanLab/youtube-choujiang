import type { JSX } from "@solidjs/web";
import locales from "./i18n/locales";

export default function Document(props: { children?: JSX.Element }) {
  return (
    <html lang="zh-CN" data-theme="light">
      <head>
        <meta charset="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>YouTube抽奖助手</title>
        <link
          rel="icon"
          href="/assets/brand/favicon.ico"
          sizes="16x16 32x32 48x48 64x64"
        />
        <link
          rel="icon"
          type="image/png"
          sizes="16x16"
          href="/assets/brand/favicon-16.png"
        />
        <link
          rel="icon"
          type="image/png"
          sizes="32x32"
          href="/assets/brand/favicon-32.png"
        />
        <link
          rel="icon"
          type="image/svg+xml"
          sizes="any"
          href="/assets/brand/favicon.svg"
        />
        <link
          rel="apple-touch-icon"
          sizes="180x180"
          href="/assets/brand/apple-touch-icon.png"
        />
        <script>
          {`try{document.documentElement.dataset.theme=localStorage.getItem("giveaway-theme")||"light"}catch{};if(location.pathname===${JSON.stringify(locales.en)}||location.pathname.startsWith(${JSON.stringify(locales.en + "/")}))document.documentElement.lang="en";`}
        </script>
      </head>
      <body>{props.children}</body>
    </html>
  );
}
