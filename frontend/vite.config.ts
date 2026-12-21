import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

// The template's typed-events plugin (@wailsio/runtime/plugins/vite) is not used:
// it makes `vite build` and Vitest fail until `wails3 generate bindings` has run.
// The app does register typed events (`application.RegisterEvent` in main.go),
// but src/api imports their names and payload types straight from bindings/.
export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: [react()],
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test/setup.ts"],
  },
});
