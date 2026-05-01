import { type Context } from "elysia";
import type {
  AssignUserRolesBody,
  CreateUserAccountBody,
  CreateUserBody,
  ListUsersQuery,
  ResetUserPasswordBody,
  RoleIdParams,
  SessionIdParams,
  SetUserDepartmentBody,
  UpdateUserBody,
  UserIdParams,
} from "@/api/users/models";
import type { UsersService } from "@/service/users/service";
import { notImplemented, sendHttpError } from "@/utils/http";

export interface UsersHandlerDeps {
  usersService: UsersService;
}

type UserByIdContext = Context & { params: UserIdParams };
type UpdateUserContext = Context & { params: UserIdParams; body: UpdateUserBody };
type RoleByIdContext = Context & { params: RoleIdParams };
type SessionByIdContext = Context & { params: SessionIdParams };
type AssignUserRolesContext = Context & { params: UserIdParams; body: AssignUserRolesBody };
type SetDepartmentContext = Context & { params: UserIdParams; body: SetUserDepartmentBody };
type CreateUserContext = Context & { body: CreateUserBody };
type CreateUserAccountContext = Context & { params: UserIdParams; body: CreateUserAccountBody };
type ResetUserPasswordContext = Context & { params: UserIdParams; body: ResetUserPasswordBody };

export function createUsersHandlers(deps: UsersHandlerDeps) {
  const listUsersHandler = async (c: Context) => {
    try {
      const query = c.query as ListUsersQuery;
      const result = await deps.usersService.listUsers(query);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const getUserHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.getUser(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const createUserHandler = async (c: Context) => {
    try {
      const body = (c as CreateUserContext).body;
      const result = await deps.usersService.createUser(body);
      c.set.status = 201;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const updateUserHandler = async (c: Context) => {
    try {
      const { userId } = (c as UpdateUserContext).params;
      const body = (c as UpdateUserContext).body;
      const result = await deps.usersService.updateUser(userId, body);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const activateUserHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.activateUser(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const deactivateUserHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.deactivateUser(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const listUserAccountsHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.listUserAccounts(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const listUserSessionsHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.listUserSessions(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const revokeUserSessionHandler = async (c: Context) => {
    try {
      const { userId, sessionId } = (c as SessionByIdContext).params;
      await deps.usersService.revokeUserSession(userId, sessionId);
      c.set.status = 200;
      return { message: "Session revoked" };
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const listUserRolesHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.listUserRoles(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const assignUserRolesHandler = async (c: Context) => {
    try {
      const { userId } = (c as AssignUserRolesContext).params;
      const body = (c as AssignUserRolesContext).body;
      const result = await deps.usersService.assignUserRoles(userId, body);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const removeUserRoleHandler = async (c: Context) => {
    try {
      const { userId, roleId } = (c as RoleByIdContext).params;
      const result = await deps.usersService.removeUserRole(userId, roleId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const setUserDepartmentHandler = async (c: Context) => {
    try {
      const { userId } = (c as SetDepartmentContext).params;
      const body = (c as SetDepartmentContext).body;
      const result = await deps.usersService.setUserDepartment(userId, body);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const clearUserDepartmentHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.clearUserDepartment(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const createUserAccountHandler = async (c: Context) => {
    try {
      const { userId } = (c as CreateUserAccountContext).params;
      const body = (c as CreateUserAccountContext).body;
      const result = await deps.usersService.createUserAccount(userId, body);
      c.set.status = 201;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const resetUserPasswordHandler = async (c: Context) => {
    try {
      const { userId } = (c as ResetUserPasswordContext).params;
      const body = (c as ResetUserPasswordContext).body;
      await deps.usersService.resetUserPassword(userId, body);
      c.set.status = 200;
      return { message: "Password reset successful" };
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const listUserNotificationsHandler = async (c: Context) => {
    try {
      const { userId } = (c as UserByIdContext).params;
      const result = await deps.usersService.listUserNotifications(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  return {
    listUsersHandler,
    createUserHandler,
    getUserHandler,
    updateUserHandler,
    activateUserHandler,
    deactivateUserHandler,
    listUserAccountsHandler,
    createUserAccountHandler,
    listUserSessionsHandler,
    revokeUserSessionHandler,
    resetUserPasswordHandler,
    listUserNotificationsHandler,
    listUserRolesHandler,
    assignUserRolesHandler,
    removeUserRoleHandler,
    setUserDepartmentHandler,
    clearUserDepartmentHandler,
    notImplemented,
  };
}
