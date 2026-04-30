import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/posters",
});

export { router as postersRouter };
