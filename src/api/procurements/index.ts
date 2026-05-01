import { Elysia } from "elysia";
import {
  approveProcurementApprovalHandler,
  createProcurementApprovalHandler,
  createProcurementHandler,
  deleteProcurementFinanceLedgerLinkHandler,
  deleteProcurementHandler,
  getProcurementHandler,
  listProcurementApprovalsHandler,
  listProcurementFinanceLedgersHandler,
  listProcurementsHandler,
  rejectProcurementApprovalHandler,
  updateProcurementHandler,
  upsertProcurementFinanceLedgerLinkHandler,
} from "@/api/procurements/handler";

const router = new Elysia({
  prefix: "/procurements",
});

router.get("", listProcurementsHandler);
router.post("", createProcurementHandler);
router.get("/:procurementId", getProcurementHandler);
router.patch("/:procurementId", updateProcurementHandler);
router.delete("/:procurementId", deleteProcurementHandler);
router.get("/:procurementId/approvals", listProcurementApprovalsHandler);
router.post("/:procurementId/approvals", createProcurementApprovalHandler);
router.post("/:procurementId/approvals/:approvalId/approve", approveProcurementApprovalHandler);
router.post("/:procurementId/approvals/:approvalId/reject", rejectProcurementApprovalHandler);
router.get("/:procurementId/finance-ledgers", listProcurementFinanceLedgersHandler);
router.post(
  "/:procurementId/finance-ledgers/:ledgerId/link",
  upsertProcurementFinanceLedgerLinkHandler,
);
router.delete(
  "/:procurementId/finance-ledgers/:ledgerId/link",
  deleteProcurementFinanceLedgerLinkHandler,
);

export { router as procurementsRouter };
