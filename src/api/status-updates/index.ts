import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/status-updates",
});

export { router as statusUpdatesRouter };
