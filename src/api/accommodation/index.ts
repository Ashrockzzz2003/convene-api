import { Elysia } from "elysia";
import {
  cancelStayHandler,
  checkInStayHandler,
  checkOutStayHandler,
  createLocationHandler,
  createRoomHandler,
  createStayHandler,
  deleteLocationHandler,
  deleteRoomHandler,
  deleteStayHandler,
  getLocationHandler,
  getRoomHandler,
  getStayHandler,
  listLocationsHandler,
  listLocationRoomsHandler,
  listStaysHandler,
  updateLocationHandler,
  updateRoomHandler,
  updateStayHandler,
} from "@/api/accommodation/handler";

const router = new Elysia({
  prefix: "/accommodation",
});

router.get("/locations", listLocationsHandler);
router.post("/locations", createLocationHandler);
router.get("/locations/:locationId", getLocationHandler);
router.patch("/locations/:locationId", updateLocationHandler);
router.delete("/locations/:locationId", deleteLocationHandler);
router.get("/locations/:locationId/rooms", listLocationRoomsHandler);
router.post("/locations/:locationId/rooms", createRoomHandler);
router.get("/rooms/:roomId", getRoomHandler);
router.patch("/rooms/:roomId", updateRoomHandler);
router.delete("/rooms/:roomId", deleteRoomHandler);
router.get("/stays", listStaysHandler);
router.post("/stays", createStayHandler);
router.get("/stays/:stayId", getStayHandler);
router.patch("/stays/:stayId", updateStayHandler);
router.delete("/stays/:stayId", deleteStayHandler);
router.post("/stays/:stayId/check-in", checkInStayHandler);
router.post("/stays/:stayId/check-out", checkOutStayHandler);
router.post("/stays/:stayId/cancel", cancelStayHandler);

export { router as accommodationRouter };
