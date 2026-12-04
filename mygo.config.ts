import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "RepoOtter",
  slug: "repo-otter",
  identifier: "dev.repootter.repootter",
  version: "0.1.7-beta",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  // mac 打包用的签名身份不写在这里：证书里有持有人的姓名，而配置文件是
  // 公开的。构建时用 MACOS_SIGNING_IDENTITY 环境变量传给 tools/build-all.sh，
  // 由它转成 mygo build 的 -sign。没给就用默认的 ad hoc（`-`）。
  // 公证（notarize）：Apple 要求的分发步骤，没有它用户双击会看到「Apple
  // 无法验证」。凭据由 `xcrun notarytool store-credentials notarytool` 存在
  // 钥匙串里，profile 名 notarytool。
  macos: {
    notarize: {
      keychainProfile: "notarytool",
    },
  },
  // 自更新：mygo keygen 生成的 Ed25519 密钥对。只有用私钥签过的版本才会被安装，
  // 公钥写在这里，私钥不进仓库（构建时用 MYGO_UPDATER_PRIVATE_KEY 传入）。
  //
  // 清单与签名归档放在 static.repootter.dev（repootter-files 桶）：那个域名
  // 配了 CORS，WebView 里的 fetch 才拿得到；GitHub Release 的资产不带
  // CORS 头，浏览器会拦掉。tools/publish.sh 把这些文件传上去。
  updates: {
    publicKey: "yVD2+s7CbeGeAWUusr7Pzj2j/Ht+DBfM7uGgzwEtZ6c=",
    url: "https://static.repootter.dev",
    deltas: 3,
  },
  // Phones: `mygo dev -platform ios` and `-platform android` run the app on a
  // simulator, an emulator or a device (`mygo devices` lists them, and
  // `mygo doctor` tells what is missing). What devices and stores need:
  // ios: { team: "ABCDE12345", infoPlist: { NSCameraUsageDescription: "Scan receipts." } },
  // android: { keystore: "upload.jks", keyAlias: "upload", permissions: ["CAMERA"] },
});
