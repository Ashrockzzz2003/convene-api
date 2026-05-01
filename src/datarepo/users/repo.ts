import type { PrismaClient } from "@/generated/client";
import type { NotificationType, OrgName, UserType } from "@/types/constants";
import { AppError } from "@/utils/errors";

export interface UserListItem {
  id: string;
  name: string;
  email: string;
  phone: string;
  type: UserType;
  isActive: boolean;
  createdAt: Date;
  updatedAt: Date;
}

export interface UserSessionItem {
  id: string;
  userId: string;
  expiresAt: Date;
  ipAddress: string | null;
  userAgent: string | null;
  createdAt: Date;
  updatedAt: Date;
}

export interface UserAccountItem {
  id: string;
  userId: string;
  providerId: string;
  scope: string[];
  createdAt: Date;
  updatedAt: Date;
}

export interface UserNotificationItem {
  id: string;
  title: string;
  desc: string;
  notificationType: NotificationType;
  venueId: string | null;
  createdAt: Date;
  updatedAt: Date;
}

export interface UsersRepo {
  listUsers(input: { q?: string; limit: number; offset: number }): Promise<UserListItem[]>;
  countUsers(input: { q?: string }): Promise<number>;
  findUserById(userId: string): Promise<UserListItem | null>;
  updateUserById(
    userId: string,
    input: { name?: string; phone?: string; type?: UserType },
  ): Promise<UserListItem>;
  listUserSessions(userId: string): Promise<UserSessionItem[]>;
  listUserAccounts(userId: string): Promise<UserAccountItem[]>;
  createUser(input: {
    name: string;
    email: string;
    phone: string;
    type: UserType;
    orgName: OrgName;
    orgId: string;
    isMale?: boolean;
    department?: string;
  }): Promise<UserListItem>;
  createUserAccount(input: {
    userId: string;
    providerId: string;
    passwordHash?: string;
    scope?: string[];
  }): Promise<UserAccountItem>;
  findCredentialsAccountByUserId(
    userId: string,
  ): Promise<{ id: string; userId: string; providerId: string; password: string | null } | null>;
  updateAccountPasswordByAccountId(accountId: string, passwordHash: string): Promise<void>;
  listUserNotifications(userId: string): Promise<UserNotificationItem[]>;
  revokeUserSessionById(userId: string, sessionId: string): Promise<void>;
  deleteSessionsByUserId(userId: string): Promise<void>;
  updateUserDepartment(
    userId: string,
    department: string | null,
  ): Promise<{ id: string; department: string | null; updatedAt: Date }>;
  setUserActiveStatus(
    userId: string,
    isActive: boolean,
  ): Promise<{ id: string; isActive: boolean; updatedAt: Date }>;
}

export class UsersDataRepo implements UsersRepo {
  constructor(private readonly prisma: PrismaClient) {}

  private toUserListItem(user: {
    id: string;
    name: string;
    email: string;
    phone: string;
    type: string;
    isActive: boolean;
    createdAt: Date;
    updatedAt: Date;
  }): UserListItem {
    return {
      ...user,
      type: user.type as UserType,
    };
  }

  private toUserNotificationItem(notification: {
    id: string;
    title: string;
    desc: string;
    notificationType: string;
    venueId: string | null;
    createdAt: Date;
    updatedAt: Date;
  }): UserNotificationItem {
    return {
      ...notification,
      notificationType: notification.notificationType as NotificationType,
    };
  }

  async listUsers(input: { q?: string; limit: number; offset: number }): Promise<UserListItem[]> {
    try {
      const users = await this.prisma.user.findMany({
        where: input.q
          ? {
              OR: [
                { name: { contains: input.q, mode: "insensitive" } },
                { email: { contains: input.q, mode: "insensitive" } },
              ],
            }
          : undefined,
        orderBy: {
          createdAt: "desc",
        },
        skip: input.offset,
        take: input.limit,
        select: {
          id: true,
          name: true,
          email: true,
          phone: true,
          type: true,
          isActive: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return users.map((user) => this.toUserListItem(user));
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to list users", cause });
    }
  }

  async countUsers(input: { q?: string }): Promise<number> {
    try {
      return await this.prisma.user.count({
        where: input.q
          ? {
              OR: [
                { name: { contains: input.q, mode: "insensitive" } },
                { email: { contains: input.q, mode: "insensitive" } },
              ],
            }
          : undefined,
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to count users", cause });
    }
  }

  async findUserById(userId: string): Promise<UserListItem | null> {
    try {
      const user = await this.prisma.user.findUnique({
        where: { id: userId },
        select: {
          id: true,
          name: true,
          email: true,
          phone: true,
          type: true,
          isActive: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return user ? this.toUserListItem(user) : null;
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to fetch user by id", cause });
    }
  }

  async updateUserById(
    userId: string,
    input: { name?: string; phone?: string; type?: UserType },
  ): Promise<UserListItem> {
    try {
      const user = await this.prisma.user.update({
        where: { id: userId },
        data: {
          name: input.name,
          phone: input.phone,
          type: input.type,
        },
        select: {
          id: true,
          name: true,
          email: true,
          phone: true,
          type: true,
          isActive: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return this.toUserListItem(user);
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to update user", cause });
    }
  }

  async listUserSessions(userId: string): Promise<UserSessionItem[]> {
    try {
      return await this.prisma.session.findMany({
        where: { userId },
        orderBy: { createdAt: "desc" },
        select: {
          id: true,
          userId: true,
          expiresAt: true,
          ipAddress: true,
          userAgent: true,
          createdAt: true,
          updatedAt: true,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to list user sessions", cause });
    }
  }

  async listUserAccounts(userId: string): Promise<UserAccountItem[]> {
    try {
      return await this.prisma.account.findMany({
        where: { userId },
        orderBy: { createdAt: "desc" },
        select: {
          id: true,
          userId: true,
          providerId: true,
          scope: true,
          createdAt: true,
          updatedAt: true,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to list user accounts", cause });
    }
  }

  async createUser(input: {
    name: string;
    email: string;
    phone: string;
    type: UserType;
    orgName: OrgName;
    orgId: string;
    isMale?: boolean;
    department?: string;
  }): Promise<UserListItem> {
    try {
      const user = await this.prisma.user.create({
        data: {
          name: input.name,
          email: input.email,
          emailVerified: false,
          phone: input.phone,
          type: input.type,
          orgName: input.orgName,
          orgId: input.orgId,
          isMale: input.isMale,
          department: input.department,
        },
        select: {
          id: true,
          name: true,
          email: true,
          phone: true,
          type: true,
          isActive: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return this.toUserListItem(user);
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to create user", cause });
    }
  }

  async createUserAccount(input: {
    userId: string;
    providerId: string;
    passwordHash?: string;
    scope?: string[];
  }): Promise<UserAccountItem> {
    try {
      return await this.prisma.account.create({
        data: {
          userId: input.userId,
          providerId: input.providerId,
          password: input.passwordHash,
          scope: input.scope ?? [],
        },
        select: {
          id: true,
          userId: true,
          providerId: true,
          scope: true,
          createdAt: true,
          updatedAt: true,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to create user account", cause });
    }
  }

  async findCredentialsAccountByUserId(
    userId: string,
  ): Promise<{ id: string; userId: string; providerId: string; password: string | null } | null> {
    try {
      return await this.prisma.account.findFirst({
        where: {
          userId,
          providerId: "credentials",
        },
        select: {
          id: true,
          userId: true,
          providerId: true,
          password: true,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to fetch credentials account", cause });
    }
  }

  async updateAccountPasswordByAccountId(accountId: string, passwordHash: string): Promise<void> {
    try {
      await this.prisma.account.update({
        where: { id: accountId },
        data: { password: passwordHash },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to update account password", cause });
    }
  }

  async listUserNotifications(userId: string): Promise<UserNotificationItem[]> {
    try {
      const notifications = await this.prisma.notification.findMany({
        where: { whoId: userId },
        orderBy: { createdAt: "desc" },
        select: {
          id: true,
          title: true,
          desc: true,
          notificationType: true,
          venueId: true,
          createdAt: true,
          updatedAt: true,
        },
      });
      return notifications.map((notification) => this.toUserNotificationItem(notification));
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to list user notifications", cause });
    }
  }

  async revokeUserSessionById(userId: string, sessionId: string): Promise<void> {
    try {
      await this.prisma.session.deleteMany({
        where: {
          id: sessionId,
          userId,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to revoke user session", cause });
    }
  }

  async deleteSessionsByUserId(userId: string): Promise<void> {
    try {
      await this.prisma.session.deleteMany({
        where: { userId },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to revoke all user sessions", cause });
    }
  }

  async updateUserDepartment(
    userId: string,
    department: string | null,
  ): Promise<{ id: string; department: string | null; updatedAt: Date }> {
    try {
      return await this.prisma.user.update({
        where: { id: userId },
        data: { department },
        select: {
          id: true,
          department: true,
          updatedAt: true,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to update user department", cause });
    }
  }

  async setUserActiveStatus(
    userId: string,
    isActive: boolean,
  ): Promise<{ id: string; isActive: boolean; updatedAt: Date }> {
    try {
      return await this.prisma.user.update({
        where: { id: userId },
        data: { isActive },
        select: {
          id: true,
          isActive: true,
          updatedAt: true,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", { message: "Failed to update user active status", cause });
    }
  }
}

export function createUsersRepo(prisma: PrismaClient): UsersRepo {
  return new UsersDataRepo(prisma);
}
