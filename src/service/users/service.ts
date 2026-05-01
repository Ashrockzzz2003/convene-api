import type {
  AssignUserRolesBody,
  CreateUserAccountBody,
  CreateUserBody,
  ListUsersQuery,
  ResetUserPasswordBody,
  SetUserDepartmentBody,
  UpdateUserBody,
} from "@/api/users/models";
import { argon2id, hash } from "argon2";
import type { UsersRepo } from "@/datarepo/users/repo";
import { USER_TYPES } from "@/types/constants";
import type { NotificationType, UserType } from "@/types/constants";
import { AppError } from "@/utils/errors";

export interface UsersService {
  listUsers(input: ListUsersQuery): Promise<{
    items: Array<{
      id: string;
      name: string;
      email: string;
      phone: string;
      type: UserType;
      createdAt: Date;
      updatedAt: Date;
    }>;
    pagination: { limit: number; offset: number; total: number };
  }>;
  getUser(userId: string): Promise<{
    id: string;
    name: string;
    email: string;
    phone: string;
    type: UserType;
    isActive: boolean;
    createdAt: Date;
    updatedAt: Date;
  }>;
  updateUser(
    userId: string,
    input: UpdateUserBody,
  ): Promise<{
    id: string;
    name: string;
    email: string;
    phone: string;
    type: UserType;
    isActive: boolean;
    createdAt: Date;
    updatedAt: Date;
  }>;
  listUserSessions(userId: string): Promise<{
    sessions: Array<{
      id: string;
      userId: string;
      expiresAt: Date;
      ipAddress: string | null;
      userAgent: string | null;
      createdAt: Date;
      updatedAt: Date;
    }>;
  }>;
  listUserAccounts(userId: string): Promise<{
    accounts: Array<{
      id: string;
      userId: string;
      providerId: string;
      scope: string[];
      createdAt: Date;
      updatedAt: Date;
    }>;
  }>;
  revokeUserSession(userId: string, sessionId: string): Promise<void>;
  listUserRoles(userId: string): Promise<{ roles: UserType[] }>;
  assignUserRoles(userId: string, input: AssignUserRolesBody): Promise<{ roles: UserType[] }>;
  removeUserRole(userId: string, roleId: string): Promise<{ roles: UserType[] }>;
  setUserDepartment(
    userId: string,
    input: SetUserDepartmentBody,
  ): Promise<{ userId: string; department: string | null }>;
  clearUserDepartment(userId: string): Promise<{ userId: string; department: string | null }>;
  createUser(input: CreateUserBody): Promise<{
    id: string;
    name: string;
    email: string;
    phone: string;
    type: UserType;
    isActive: boolean;
    createdAt: Date;
    updatedAt: Date;
  }>;
  createUserAccount(
    userId: string,
    input: CreateUserAccountBody,
  ): Promise<{
    id: string;
    userId: string;
    providerId: string;
    scope: string[];
    createdAt: Date;
    updatedAt: Date;
  }>;
  resetUserPassword(userId: string, input: ResetUserPasswordBody): Promise<void>;
  listUserNotifications(userId: string): Promise<{
    notifications: Array<{
      id: string;
      title: string;
      desc: string;
      notificationType: NotificationType;
      venueId: string | null;
      createdAt: Date;
      updatedAt: Date;
    }>;
  }>;
  activateUser(userId: string): Promise<{ userId: string; isActive: boolean }>;
  deactivateUser(userId: string): Promise<{ userId: string; isActive: boolean }>;
}

export interface UsersServiceDeps {
  usersRepo: UsersRepo;
}

export function createUsersService(deps: UsersServiceDeps): UsersService {
  const parseLimit = (value?: string): number => {
    const parsed = Number(value ?? "20");
    if (!Number.isFinite(parsed) || parsed < 1) {
      return 20;
    }
    return Math.min(100, Math.trunc(parsed));
  };

  const parseOffset = (value?: string): number => {
    const parsed = Number(value ?? "0");
    if (!Number.isFinite(parsed) || parsed < 0) {
      return 0;
    }
    return Math.trunc(parsed);
  };

  const getUser = async (userId: string) => {
    const user = await deps.usersRepo.findUserById(userId);
    if (!user) {
      throw new AppError("NOT_FOUND", { message: "User not found" });
    }

    return user;
  };

  const listUsers = async (input: ListUsersQuery) => {
    const limit = parseLimit(input.limit);
    const offset = parseOffset(input.offset);

    const [items, total] = await Promise.all([
      deps.usersRepo.listUsers({
        q: input.q,
        limit,
        offset,
      }),
      deps.usersRepo.countUsers({
        q: input.q,
      }),
    ]);

    return {
      items,
      pagination: {
        limit,
        offset,
        total,
      },
    };
  };

  const updateUser = async (userId: string, input: UpdateUserBody) => {
    await getUser(userId);
    return deps.usersRepo.updateUserById(userId, input);
  };

  const listUserSessions = async (userId: string) => {
    await getUser(userId);
    const sessions = await deps.usersRepo.listUserSessions(userId);
    return { sessions };
  };

  const listUserAccounts = async (userId: string) => {
    await getUser(userId);
    const accounts = await deps.usersRepo.listUserAccounts(userId);
    return { accounts };
  };

  const createUser = async (input: CreateUserBody) => {
    const user = await deps.usersRepo.createUser({
      name: input.name,
      email: input.email,
      phone: input.phone,
      type: input.type,
      orgName: input.orgName,
      orgId: input.orgId,
      isMale: input.isMale,
      department: input.department,
    });

    if (input.password) {
      const passwordHash = await hash(input.password, { type: argon2id });
      await deps.usersRepo.createUserAccount({
        userId: user.id,
        providerId: "credentials",
        passwordHash,
      });
    }

    return user;
  };

  const createUserAccount = async (userId: string, input: CreateUserAccountBody) => {
    await getUser(userId);
    const passwordHash = input.password
      ? await hash(input.password, { type: argon2id })
      : undefined;

    return deps.usersRepo.createUserAccount({
      userId,
      providerId: input.providerId,
      passwordHash,
      scope: input.scope,
    });
  };

  const resetUserPassword = async (userId: string, input: ResetUserPasswordBody): Promise<void> => {
    await getUser(userId);
    const account = await deps.usersRepo.findCredentialsAccountByUserId(userId);
    if (!account) {
      throw new AppError("NOT_FOUND", { message: "Credentials account not found" });
    }

    const passwordHash = await hash(input.newPassword, { type: argon2id });
    await deps.usersRepo.updateAccountPasswordByAccountId(account.id, passwordHash);
    await deps.usersRepo.deleteSessionsByUserId(userId);
  };

  const listUserRoles = async (userId: string) => {
    const user = await getUser(userId);
    return { roles: [user.type] };
  };

  const assignUserRoles = async (userId: string, input: AssignUserRolesBody) => {
    const role = input.roles[0];
    const updated = await deps.usersRepo.updateUserById(userId, { type: role });
    return { roles: [updated.type] };
  };

  const removeUserRole = async (userId: string, roleId: string) => {
    const user = await getUser(userId);
    if (user.type !== roleId) {
      throw new AppError("NOT_FOUND", { message: "Role not assigned to user" });
    }

    const updated = await deps.usersRepo.updateUserById(userId, { type: USER_TYPES.OTHER });
    return { roles: [updated.type] };
  };

  const setUserDepartment = async (userId: string, input: SetUserDepartmentBody) => {
    await getUser(userId);
    const updated = await deps.usersRepo.updateUserDepartment(userId, input.department);
    return { userId: updated.id, department: updated.department };
  };

  const clearUserDepartment = async (userId: string) => {
    await getUser(userId);
    const updated = await deps.usersRepo.updateUserDepartment(userId, null);
    return { userId: updated.id, department: updated.department };
  };

  const revokeUserSession = async (userId: string, sessionId: string): Promise<void> => {
    await getUser(userId);
    const sessions = await deps.usersRepo.listUserSessions(userId);
    const exists = sessions.some((session) => session.id === sessionId);
    if (!exists) {
      throw new AppError("NOT_FOUND", { message: "Session not found" });
    }

    await deps.usersRepo.revokeUserSessionById(userId, sessionId);
  };

  const listUserNotifications = async (userId: string) => {
    await getUser(userId);
    const notifications = await deps.usersRepo.listUserNotifications(userId);
    return { notifications };
  };

  const activateUser = async (userId: string) => {
    await getUser(userId);
    const updated = await deps.usersRepo.setUserActiveStatus(userId, true);
    return { userId: updated.id, isActive: updated.isActive };
  };

  const deactivateUser = async (userId: string) => {
    await getUser(userId);
    const updated = await deps.usersRepo.setUserActiveStatus(userId, false);
    await deps.usersRepo.deleteSessionsByUserId(userId);
    return { userId: updated.id, isActive: updated.isActive };
  };

  return {
    listUsers,
    getUser,
    updateUser,
    listUserSessions,
    listUserAccounts,
    revokeUserSession,
    listUserRoles,
    assignUserRoles,
    removeUserRole,
    setUserDepartment,
    clearUserDepartment,
    createUser,
    createUserAccount,
    resetUserPassword,
    listUserNotifications,
    activateUser,
    deactivateUser,
  };
}
