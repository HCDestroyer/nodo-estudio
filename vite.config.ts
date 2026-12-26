import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { fileURLToPath } from "node:url";

// The page of Nodo Estudio (ui), built into the program (web/dist), which serves it to its window and to the phone.
export default defineConfig({
  root: fileURLToPath(new URL("./ui", import.meta.url)),
  base: "./",
  plugins: [react(), tailwindcss()],
  build: {
    target: "es2022",
    sourcemap: false,
    outDir: fileURLToPath(new URL("./web/dist", import.meta.url)),
    emptyOutDir: true,
    // The page of the window and the phone, and those that the engine draws: over the picture, and the savers.
    rollupOptions: { input: ["index.html", "capa.html", "salva.html"].map((f) => fileURLToPath(new URL(`./ui/${f}`, import.meta.url))) },
    chunkSizeWarningLimit: 1200, // a local program: no network between it and its window
  },
});
