import { Elysia } from "elysia";
import { healthHandler } from "@/api/health/handler";

const router = new Elysia({
  prefix: "/health",
});

router.get("", healthHandler);

export { router as healthRouter };
