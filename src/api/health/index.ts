import { Elysia } from "elysia";
import { healthHandler } from "@/api/health/service";

const router = new Elysia({
  prefix: "/health",
});

router.get("", healthHandler);

export { router as healthRouter };
