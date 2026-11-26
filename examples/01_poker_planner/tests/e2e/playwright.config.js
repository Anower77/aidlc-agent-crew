const { defineConfig } = require("@playwright/test");

module.exports = defineConfig({
  testDir: ".",
  use: { baseURL: "http://localhost:8765" },
  webServer: {
    command: "python3 -m http.server 8765",
    cwd: "../web",
    url: "http://localhost:8765/",
    reuseExistingServer: true,
  },
});
