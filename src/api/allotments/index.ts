import { Elysia } from "elysia";

const router = new Elysia({
  prefix: "/allotments",
});

export { router as allotmentsRouter };
