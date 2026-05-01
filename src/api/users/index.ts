import { Elysia } from "elysia";
import { createUsersHandlers } from "@/api/users/handler";
import {
  assignUserRolesRequestValidator,
  createUserAccountRequestValidator,
  createUserRequestValidator,
  listUsersRequestQueryValidator,
  resetUserPasswordRequestValidator,
  roleIdRequestParamsValidator,
  sessionIdRequestParamsValidator,
  setUserDepartmentRequestValidator,
  updateUserRequestValidator,
  userIdRequestParamsValidator,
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
  query: listUsersRequestQueryValidator,
});
router.post("", handlers.createUserHandler, {
  body: createUserRequestValidator,
});
router.get("/:userId", handlers.getUserHandler, {
  params: userIdRequestParamsValidator,
});
router.patch("/:userId", handlers.updateUserHandler, {
  params: userIdRequestParamsValidator,
  body: updateUserRequestValidator,
});
router.post("/:userId/activate", handlers.activateUserHandler, {
  params: userIdRequestParamsValidator,
});
router.post("/:userId/deactivate", handlers.deactivateUserHandler, {
  params: userIdRequestParamsValidator,
});
router.post("/:userId/reset-password", handlers.resetUserPasswordHandler, {
  params: userIdRequestParamsValidator,
  body: resetUserPasswordRequestValidator,
});
router.get("/:userId/roles", handlers.listUserRolesHandler, {
  params: userIdRequestParamsValidator,
});
router.post("/:userId/roles", handlers.assignUserRolesHandler, {
  params: userIdRequestParamsValidator,
  body: assignUserRolesRequestValidator,
});
router.delete("/:userId/roles/:roleId", handlers.removeUserRoleHandler, {
  params: roleIdRequestParamsValidator,
});
router.put("/:userId/department", handlers.setUserDepartmentHandler, {
  params: userIdRequestParamsValidator,
  body: setUserDepartmentRequestValidator,
});
router.delete("/:userId/department", handlers.clearUserDepartmentHandler, {
  params: userIdRequestParamsValidator,
});
router.get("/:userId/accounts", handlers.listUserAccountsHandler, {
  params: userIdRequestParamsValidator,
});
router.post("/:userId/accounts", handlers.createUserAccountHandler, {
  params: userIdRequestParamsValidator,
  body: createUserAccountRequestValidator,
});
router.get("/:userId/sessions", handlers.listUserSessionsHandler, {
  params: userIdRequestParamsValidator,
});
router.delete("/:userId/sessions/:sessionId", handlers.revokeUserSessionHandler, {
  params: sessionIdRequestParamsValidator,
});
router.get("/:userId/notifications", handlers.listUserNotificationsHandler, {
  params: userIdRequestParamsValidator,
});

export { router as usersRouter };
