import { Elysia } from "elysia";
import {
  confirmBillUploadHandler,
  createBillHandler,
  deleteBillHandler,
  getBillHandler,
  listBillsHandler,
  markBillFailedHandler,
  updateBillHandler,
} from "@/api/bills/handler";

const router = new Elysia({
  prefix: "/bills",
});

router.get("", listBillsHandler);
router.post("", createBillHandler);
router.get("/:billId", getBillHandler);
router.patch("/:billId", updateBillHandler);
router.delete("/:billId", deleteBillHandler);
router.post("/:billId/confirm-upload", confirmBillUploadHandler);
router.post("/:billId/mark-failed", markBillFailedHandler);

export { router as billsRouter };
