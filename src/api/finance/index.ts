import { Elysia } from "elysia";
import {
  approveFinanceApprovalHandler,
  createFinanceApprovalHandler,
  createFinanceLedgerHandler,
  deleteFinanceLedgerBillLinkHandler,
  deleteFinanceLedgerHandler,
  getFinanceLedgerHandler,
  listFinanceApprovalsHandler,
  listFinanceLedgerBillsHandler,
  listFinanceLedgersHandler,
  rejectFinanceApprovalHandler,
  updateFinanceLedgerHandler,
  upsertFinanceLedgerBillLinkHandler,
} from "@/api/finance/handler";

const router = new Elysia({
  prefix: "/finance-ledgers",
});

router.get("", listFinanceLedgersHandler);
router.post("", createFinanceLedgerHandler);
router.get("/:ledgerId", getFinanceLedgerHandler);
router.patch("/:ledgerId", updateFinanceLedgerHandler);
router.delete("/:ledgerId", deleteFinanceLedgerHandler);
router.get("/:ledgerId/approvals", listFinanceApprovalsHandler);
router.post("/:ledgerId/approvals", createFinanceApprovalHandler);
router.post("/:ledgerId/approvals/:approvalId/approve", approveFinanceApprovalHandler);
router.post("/:ledgerId/approvals/:approvalId/reject", rejectFinanceApprovalHandler);
router.get("/:ledgerId/bills", listFinanceLedgerBillsHandler);
router.post("/:ledgerId/bills/:billId/link", upsertFinanceLedgerBillLinkHandler);
router.delete("/:ledgerId/bills/:billId/link", deleteFinanceLedgerBillLinkHandler);

export { router as financeRouter };
