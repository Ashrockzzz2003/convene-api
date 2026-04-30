import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/notifications",
});

export { router as notificationsRouter };
