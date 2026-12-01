import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "RepoOtter",
  slug: "repo-otter",
  identifier: "dev.repootter.repootter",
  version: "0.1.3-beta",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  // mac 打包用的签名身份不写在这里：证书上有持有人的姓名，而这个配置文件
  // 是公开的。构建时用 MACOS_SIGNING_IDENTITY 环境变量传给 tools/build-all.sh，
  // 由它转成 mygo build 的 -sign。没给就用默认的 ad hoc（`-`）。
  // Phones: `mygo dev -platform ios` and `-platform android` run the app on a
  // simulator, an emulator or a device (`mygo devices` lists them, and
  // `mygo doctor` tells what is missing). What devices and stores need:
  // ios: { team: "ABCDE12345", infoPlist: { NSCameraUsageDescription: "Scan receipts." } },
  // android: { keystore: "upload.jks", keyAlias: "upload", permissions: ["CAMERA"] },
});
