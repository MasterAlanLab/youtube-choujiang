import { defineConfig } from "vite";
import solid from "@solidjs/vite-plugin";
import tailwind from "@tailwindcss/vite";

export default defineConfig({
  plugins: [tailwind(), solid({ start: true, ssr: false })],
  server: { proxy: { "/api": "http://localhost:1323" } },
});
