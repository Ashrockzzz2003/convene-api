import { Elysia } from "elysia";
import {
  createStaffAllotmentHandler,
  deleteStaffAllotmentHandler,
  getStaffAllotmentHandler,
  listStaffAllotmentsHandler,
  reassignStaffAllotmentHandler,
  updateStaffAllotmentHandler,
  updateStaffAllotmentStatusHandler,
} from "@/api/allotments/handler";

const router = new Elysia({
  prefix: "/staff-allotments",
});

router.get("", listStaffAllotmentsHandler);
router.post("", createStaffAllotmentHandler);
router.get("/:allotmentId", getStaffAllotmentHandler);
router.patch("/:allotmentId", updateStaffAllotmentHandler);
router.delete("/:allotmentId", deleteStaffAllotmentHandler);
router.post("/:allotmentId/reassign", reassignStaffAllotmentHandler);
router.post("/:allotmentId/status", updateStaffAllotmentStatusHandler);

export { router as allotmentsRouter };
