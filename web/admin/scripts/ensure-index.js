import { copyFileSync, existsSync } from "node:fs";

if (existsSync("dist/index.vite.html")) {
  copyFileSync("dist/index.vite.html", "dist/index.html");
}
