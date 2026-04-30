import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/accommodation",
});

export { router as accommodationRouter };
