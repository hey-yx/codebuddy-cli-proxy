"use strict";

const path = require("path");
const fs = require("fs");

const sdkDir = process.env.TURING_SDK_DIR || "Z:\\opt\\turing-vendor\\turing-sdk";
const unixSdkDir = "/opt/turing-vendor/turing-sdk";
const targetDir = fs.existsSync(sdkDir) ? sdkDir : unixSdkDir;

if (!fs.existsSync(targetDir)) {
  console.error("turing-sdk directory not found:", targetDir);
  process.exit(2);
}

// Note: exact entry file / export name may vary slightly across desktop releases.
// Place the official native/turing-sdk/ folder under ops/turing-feeder/vendor/turing-sdk/
// and adjust the call below if your build exports a different method name.
const sdk = require(path.resolve(targetDir));

async function main() {
  const candidates = [
    ["getDeviceToken", sdk.getDeviceToken],
    ["getToken", sdk.getToken],
    ["generateDeviceToken", sdk.generateDeviceToken],
    ["default", typeof sdk.default === "function" ? sdk.default : null],
  ];

  for (const [name, fn] of candidates) {
    if (typeof fn === "function") {
      const result = await fn.call(sdk);
      const token =
        typeof result === "string"
          ? result.trim()
          : result && typeof result.token === "string"
            ? result.token.trim()
            : result && typeof result.deviceToken === "string"
              ? result.deviceToken.trim()
              : "";
      if (token) {
        process.stdout.write(token + "\n");
        return;
      }
      console.error(`sdk.${name}() returned empty token`);
      process.exit(3);
    }
  }

  console.error(
    "No known token method found in turing-sdk exports:",
    Object.keys(sdk || {}),
  );
  process.exit(4);
}

main().catch((err) => {
  console.error("gen-token failed:", err && err.stack ? err.stack : err);
  process.exit(1);
});
