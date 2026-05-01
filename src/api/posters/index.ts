import { Elysia } from "elysia";
import {
  addPosterCommentHandler,
  approvePosterApprovalHandler,
  createPosterApprovalHandler,
  createPosterHandler,
  createPosterVersionHandler,
  deletePosterCommentHandler,
  deletePosterHandler,
  getPosterHandler,
  hidePosterHandler,
  listPosterApprovalsHandler,
  listPosterCommentsHandler,
  listPostersHandler,
  rejectPosterApprovalHandler,
  unhidePosterHandler,
  updatePosterCommentHandler,
  updatePosterHandler,
} from "@/api/posters/handler";

const router = new Elysia({
  prefix: "/posters",
});

router.get("", listPostersHandler);
router.post("", createPosterHandler);
router.get("/:posterId", getPosterHandler);
router.patch("/:posterId", updatePosterHandler);
router.delete("/:posterId", deletePosterHandler);
router.post("/:posterId/new-version", createPosterVersionHandler);
router.post("/:posterId/hide", hidePosterHandler);
router.post("/:posterId/unhide", unhidePosterHandler);
router.get("/:posterId/approvals", listPosterApprovalsHandler);
router.post("/:posterId/approvals", createPosterApprovalHandler);
router.post("/:posterId/approvals/:approvalId/approve", approvePosterApprovalHandler);
router.post("/:posterId/approvals/:approvalId/reject", rejectPosterApprovalHandler);
router.get("/:posterId/comments", listPosterCommentsHandler);
router.post("/:posterId/comments", addPosterCommentHandler);
router.patch("/:posterId/comments/:commentId", updatePosterCommentHandler);
router.delete("/:posterId/comments/:commentId", deletePosterCommentHandler);

export { router as postersRouter };
