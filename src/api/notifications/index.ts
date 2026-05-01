import { Elysia } from "elysia";
import {
  createNotificationHandler,
  createNotificationOutboxDeadLetterHandler,
  createNotificationOutboxPublishHandler,
  createNotificationOutboxRetryHandler,
  deleteNotificationHandler,
  getNotificationHandler,
  listNotificationOutboxHandler,
  listNotificationsHandler,
  updateNotificationHandler,
} from "@/api/notifications/handler";

const router = new Elysia({
  prefix: "/notifications",
});

router.get("", listNotificationsHandler);
router.post("", createNotificationHandler);
router.get("/:notificationId", getNotificationHandler);
router.patch("/:notificationId", updateNotificationHandler);
router.delete("/:notificationId", deleteNotificationHandler);
router.get("/:notificationId/outbox", listNotificationOutboxHandler);
router.post("/:notificationId/outbox/publish", createNotificationOutboxPublishHandler);
router.post("/:notificationId/outbox/retry", createNotificationOutboxRetryHandler);
router.post("/:notificationId/outbox/dead-letter", createNotificationOutboxDeadLetterHandler);

export { router as notificationsRouter };
