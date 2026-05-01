import { Elysia } from "elysia";
import {
  activateUserHandler,
  assignUserRolesHandler,
  clearUserDepartmentHandler,
  createUserAccountHandler,
  createUserHandler,
  deactivateUserHandler,
  getUserHandler,
  listUserAccountsHandler,
  listUserNotificationsHandler,
  listUserRolesHandler,
  listUserSessionsHandler,
  listUsersHandler,
  removeUserRoleHandler,
  resetUserPasswordHandler,
  revokeUserSessionHandler,
  setUserDepartmentHandler,
  unlockUserHandler,
  updateUserHandler,
} from "@/api/users/handler";

const router = new Elysia({
  prefix: "/users",
});

router.get("", listUsersHandler);
router.post("", createUserHandler);
router.get("/:userId", getUserHandler);
router.patch("/:userId", updateUserHandler);
router.post("/:userId/activate", activateUserHandler);
router.post("/:userId/deactivate", deactivateUserHandler);
router.post("/:userId/reset-password", resetUserPasswordHandler);
router.post("/:userId/unlock", unlockUserHandler);
router.get("/:userId/roles", listUserRolesHandler);
router.post("/:userId/roles", assignUserRolesHandler);
router.delete("/:userId/roles/:roleId", removeUserRoleHandler);
router.put("/:userId/department", setUserDepartmentHandler);
router.delete("/:userId/department", clearUserDepartmentHandler);
router.get("/:userId/accounts", listUserAccountsHandler);
router.post("/:userId/accounts", createUserAccountHandler);
router.get("/:userId/sessions", listUserSessionsHandler);
router.delete("/:userId/sessions/:sessionId", revokeUserSessionHandler);
router.get("/:userId/notifications", listUserNotificationsHandler);

export { router as usersRouter };
