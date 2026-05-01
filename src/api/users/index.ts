import { Elysia } from "elysia";
import { createUsersHandlers } from "@/api/users/handler";
import {
  assignUserRolesRequestValidator,
  createUserAccountRequestValidator,
  createUserRequestValidator,
  listUsersQuerySchema,
  resetUserPasswordRequestValidator,
  roleIdParamsSchema,
  sessionIdParamsSchema,
  setUserDepartmentRequestValidator,
  updateUserRequestValidator,
  userIdParamsSchema,
} from "@/api/users/models";
import { deps } from "@/app/registry";
import { createUsersRepo } from "@/datarepo/users/repo";
import { createUsersService } from "@/service/users/service";

const usersRepo = createUsersRepo(deps.prisma);
const usersService = createUsersService({ usersRepo });
const handlers = createUsersHandlers({ usersService });

const router = new Elysia({
  prefix: "/users",
});

router.get("", handlers.listUsersHandler, {
  query: listUsersQuerySchema,
});
router.post("", handlers.createUserHandler, {
  body: createUserRequestValidator,
});
router.get("/:userId", handlers.getUserHandler, {
  params: userIdParamsSchema,
});
router.patch("/:userId", handlers.updateUserHandler, {
  params: userIdParamsSchema,
  body: updateUserRequestValidator,
});
router.post("/:userId/activate", handlers.activateUserHandler, {
  params: userIdParamsSchema,
});
router.post("/:userId/deactivate", handlers.deactivateUserHandler, {
  params: userIdParamsSchema,
});
router.post("/:userId/reset-password", handlers.resetUserPasswordHandler, {
  params: userIdParamsSchema,
  body: resetUserPasswordRequestValidator,
});
router.get("/:userId/roles", handlers.listUserRolesHandler, {
  params: userIdParamsSchema,
});
router.post("/:userId/roles", handlers.assignUserRolesHandler, {
  params: userIdParamsSchema,
  body: assignUserRolesRequestValidator,
});
router.delete("/:userId/roles/:roleId", handlers.removeUserRoleHandler, {
  params: roleIdParamsSchema,
});
router.put("/:userId/department", handlers.setUserDepartmentHandler, {
  params: userIdParamsSchema,
  body: setUserDepartmentRequestValidator,
});
router.delete("/:userId/department", handlers.clearUserDepartmentHandler, {
  params: userIdParamsSchema,
});
router.get("/:userId/accounts", handlers.listUserAccountsHandler, {
  params: userIdParamsSchema,
});
router.post("/:userId/accounts", handlers.createUserAccountHandler, {
  params: userIdParamsSchema,
  body: createUserAccountRequestValidator,
});
router.get("/:userId/sessions", handlers.listUserSessionsHandler, {
  params: userIdParamsSchema,
});
router.delete("/:userId/sessions/:sessionId", handlers.revokeUserSessionHandler, {
  params: sessionIdParamsSchema,
});
router.get("/:userId/notifications", handlers.listUserNotificationsHandler, {
  params: userIdParamsSchema,
});

export { router as usersRouter };
