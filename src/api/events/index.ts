import { Elysia } from "elysia";
import {
  approveAdHocEntryHandler,
  cancelAdHocEntryHandler,
  createAdHocEntryHandler,
  createEventHandler,
  deleteEventHandler,
  getAdHocEntryHandler,
  getEventHandler,
  getEventStatusUpdatesHandler,
  listAdHocEntriesHandler,
  listEventsHandler,
  rejectAdHocEntryHandler,
  updateAdHocEntryHandler,
  updateEventHandler,
  checkInAdHocEntryHandler,
} from "@/api/events/handler";

const router = new Elysia({
  prefix: "/events",
});

router.get("", listEventsHandler);
router.post("", createEventHandler);
router.get("/:eventId", getEventHandler);
router.patch("/:eventId", updateEventHandler);
router.delete("/:eventId", deleteEventHandler);
router.get("/:eventId/ad-hoc-entries", listAdHocEntriesHandler);
router.post("/:eventId/ad-hoc-entries", createAdHocEntryHandler);
router.get("/:eventId/ad-hoc-entries/:entryId", getAdHocEntryHandler);
router.patch("/:eventId/ad-hoc-entries/:entryId", updateAdHocEntryHandler);
router.post("/:eventId/ad-hoc-entries/:entryId/approve", approveAdHocEntryHandler);
router.post("/:eventId/ad-hoc-entries/:entryId/reject", rejectAdHocEntryHandler);
router.post("/:eventId/ad-hoc-entries/:entryId/check-in", checkInAdHocEntryHandler);
router.post("/:eventId/ad-hoc-entries/:entryId/cancel", cancelAdHocEntryHandler);
router.get("/:eventId/status-updates", getEventStatusUpdatesHandler);

export { router as eventsRouter };
