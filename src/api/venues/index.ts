import { Elysia } from "elysia";
import {
  createVenueHandler,
  deleteVenueHandler,
  getVenueEventsHandler,
  getVenueHandler,
  getVenueProcurementsHandler,
  getVenueStaffAllotmentsHandler,
  listVenuesHandler,
  updateVenueHandler,
} from "@/api/venues/handler";

const router = new Elysia({
  prefix: "/venues",
});

router.get("", listVenuesHandler);
router.post("", createVenueHandler);
router.get("/:venueId", getVenueHandler);
router.patch("/:venueId", updateVenueHandler);
router.delete("/:venueId", deleteVenueHandler);
router.get("/:venueId/events", getVenueEventsHandler);
router.get("/:venueId/staff-allotments", getVenueStaffAllotmentsHandler);
router.get("/:venueId/procurements", getVenueProcurementsHandler);

export { router as venuesRouter };
