import { defineConfig } from "vitepress";

export default defineConfig({
  title: "Convene Docs",
  description: "Documentation for the Convene backend",
  lang: "en-US",
  lastUpdated: true,
  themeConfig: {
    nav: [
      { text: "Guide", link: "/guide/getting-started" },
      { text: "API", link: "/api-overview" },
      { text: "Routes", link: "/routes" },
      { text: "Types", link: "/types" },
      { text: "Plans", link: "/plans" },
      { text: "Refactor Plan", link: "/plans/auth-users-venues-refactor" },
    ],
    sidebar: [
      {
        text: "Guide",
        items: [
          { text: "Getting Started", link: "/guide/getting-started" },
          { text: "API Overview", link: "/api-overview" },
        ],
      },
      {
        text: "Reference",
        items: [
          { text: "Routes", link: "/routes" },
          { text: "Types", link: "/types" },
          { text: "Plans", link: "/plans" },
          { text: "Auth/Users/Venues Refactor", link: "/plans/auth-users-venues-refactor" },
          { text: "Product and Domain Notes", link: "/plans/product-notes" },
        ],
      },
    ],
    search: {
      provider: "local",
    },
    socialLinks: [{ icon: "github", link: "https://github.com" }],
  },
});
