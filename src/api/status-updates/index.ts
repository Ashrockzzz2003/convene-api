import { Elysia } from "elysia";
import {
  createStatusUpdateAudienceHandler,
  createStatusUpdateHandler,
  deleteStatusUpdateAudienceHandler,
  deleteStatusUpdateHandler,
  getStatusUpdateHandler,
  listStatusUpdateAudiencesHandler,
  listStatusUpdatesHandler,
  updateStatusUpdateHandler,
} from "@/api/status-updates/handler";

const router = new Elysia({
  prefix: "/status-updates",
});

router.get("", listStatusUpdatesHandler);
router.post("", createStatusUpdateHandler);
router.get("/:statusUpdateId", getStatusUpdateHandler);
router.patch("/:statusUpdateId", updateStatusUpdateHandler);
router.delete("/:statusUpdateId", deleteStatusUpdateHandler);
router.get("/:statusUpdateId/audiences", listStatusUpdateAudiencesHandler);
router.post("/:statusUpdateId/audiences", createStatusUpdateAudienceHandler);
router.delete("/:statusUpdateId/audiences/:audienceId", deleteStatusUpdateAudienceHandler);

export { router as statusUpdatesRouter };
