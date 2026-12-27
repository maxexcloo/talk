import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";
import solid from "vite-plugin-solid";

export default defineConfig(({ command }) => {
  // `npm run dev` proxies Talk's routes to a running Talk, such as http://127.0.0.1:8788.
  const target = command === "serve" ? process.env.TALK_ORIGIN : undefined;
  if (command === "serve" && !process.env.VITEST && !target)
    throw new Error("Set TALK_ORIGIN to a running Talk");
  return {
    // Guests load the app from a path of their own.
    base: "./",
    build: { emptyOutDir: false, outDir: "dist", target: "es2023" },
    plugins: [solid(), tailwindcss()],
    server: {
      host: "127.0.0.1",
      // Talk accepts conversations only from its own origin, which the proxy stands in for.
      proxy: { "^/(guest/)?api/": { target, headers: { origin: target! }, ws: true } },
    },
  };
});
