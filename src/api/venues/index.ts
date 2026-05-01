import { Elysia } from "elysia";
import { createVenuesHandlers } from "@/api/venues/handler";
import {
  createVenueRequestValidator,
  listVenuesRequestQueryValidator,
  updateVenueRequestValidator,
  venueIdRequestParamsValidator,
} from "@/api/venues/models";
import { deps } from "@/app/registry";
import { createVenuesRepo } from "@/datarepo/venues/repo";
import { createVenuesService } from "@/service/venues/service";

const venuesRepo = createVenuesRepo(deps.prisma);
const venuesService = createVenuesService({ venuesRepo });
const handlers = createVenuesHandlers({ venuesService });

const router = new Elysia({
  prefix: "/venues",
});

router.get("", handlers.listVenuesHandler, {
  query: listVenuesRequestQueryValidator,
});
router.post("", handlers.createVenueHandler, {
  body: createVenueRequestValidator,
});
router.get("/:venueId", handlers.getVenueHandler, {
  params: venueIdRequestParamsValidator,
});
router.patch("/:venueId", handlers.updateVenueHandler, {
  params: venueIdRequestParamsValidator,
  body: updateVenueRequestValidator,
});
router.delete("/:venueId", handlers.deleteVenueHandler, {
  params: venueIdRequestParamsValidator,
});
router.get("/:venueId/events", handlers.getVenueEventsHandler, {
  params: venueIdRequestParamsValidator,
});
router.get("/:venueId/staff-allotments", handlers.getVenueStaffAllotmentsHandler, {
  params: venueIdRequestParamsValidator,
});
router.get("/:venueId/procurements", handlers.getVenueProcurementsHandler, {
  params: venueIdRequestParamsValidator,
});

export { router as venuesRouter };
