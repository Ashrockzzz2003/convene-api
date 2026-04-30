import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/venues",
});

export { router as venuesRouter };
