import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/events",
});

export { router as eventsRouter };
