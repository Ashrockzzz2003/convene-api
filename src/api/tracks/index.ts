import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/tracks",
});

export { router as tracksRouter };
