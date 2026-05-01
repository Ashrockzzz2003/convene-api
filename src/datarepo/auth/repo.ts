import type { PrismaClient } from "@/generated/client";
import type { UserType } from "@/types/constants";
import { AppError } from "@/utils/errors";

interface LoginAccountRecord {
  id: string;
  providerId: string;
  password: string | null;
}

export interface LoginUserRecord {
  id: string;
  name: string;
  email: string;
  phone: string;
  type: UserType;
  isActive: boolean;
  accounts: LoginAccountRecord[];
}

export interface CreateSessionInput {
  userId: string;
  token: string;
  expiresAt: Date;
  ipAddress?: string;
  userAgent?: string;
}

export interface AuthRepo {
  findUserForLoginByEmail(email: string): Promise<LoginUserRecord | null>;
  findUserByEmail(email: string): Promise<LoginUserRecord | null>;
  findUserById(userId: string): Promise<LoginUserRecord | null>;
  createSession(input: CreateSessionInput): Promise<void>;
  findSessionByToken(
    token: string,
  ): Promise<{ id: string; userId: string; expiresAt: Date } | null>;
  deleteSessionByToken(token: string): Promise<void>;
  deleteSessionsByUserId(userId: string): Promise<void>;
  updateAccountPasswordByAccountId(accountId: string, passwordHash: string): Promise<void>;
  updateUserProfile(
    userId: string,
    input: { name?: string; phone?: string },
  ): Promise<{ id: string; name: string; email: string; phone: string; type: UserType }>;
}

export class AuthDataRepo implements AuthRepo {
  constructor(private readonly prisma: PrismaClient) {}

  private toLoginUserRecord(user: {
    id: string;
    name: string;
    email: string;
    phone: string;
    type: string;
    isActive: boolean;
    accounts: LoginAccountRecord[];
  }): LoginUserRecord {
    return {
      ...user,
      type: user.type as UserType,
    };
  }

  async findUserForLoginByEmail(email: string): Promise<LoginUserRecord | null> {
    return this.findUserByEmail(email);
  }

  async findUserByEmail(email: string): Promise<LoginUserRecord | null> {
    try {
      const user = await this.prisma.user.findUnique({
        where: { email },
        select: {
          id: true,
          name: true,
          email: true,
          phone: true,
          type: true,
          isActive: true,
          accounts: {
            select: {
              id: true,
              providerId: true,
              password: true,
            },
          },
        },
      });
      return user ? this.toLoginUserRecord(user) : null;
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to fetch user by email",
        cause,
      });
    }
  }

  async findUserById(userId: string): Promise<LoginUserRecord | null> {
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
          accounts: {
            select: {
              id: true,
              providerId: true,
              password: true,
            },
          },
        },
      });
      return user ? this.toLoginUserRecord(user) : null;
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to fetch user by id",
        cause,
      });
    }
  }

  async createSession(input: CreateSessionInput): Promise<void> {
    try {
      await this.prisma.session.create({
        data: {
          userId: input.userId,
          token: input.token,
          expiresAt: input.expiresAt,
          ipAddress: input.ipAddress,
          userAgent: input.userAgent,
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to create auth session",
        cause,
      });
    }
  }

  async findSessionByToken(
    token: string,
  ): Promise<{ id: string; userId: string; expiresAt: Date } | null> {
    try {
      return await this.prisma.session.findUnique({
        where: { token },
        select: { id: true, userId: true, expiresAt: true },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to fetch session",
        cause,
      });
    }
  }

  async deleteSessionByToken(token: string): Promise<void> {
    try {
      await this.prisma.session.deleteMany({
        where: { token },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to delete session",
        cause,
      });
    }
  }

  async deleteSessionsByUserId(userId: string): Promise<void> {
    try {
      await this.prisma.session.deleteMany({
        where: { userId },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to delete sessions",
        cause,
      });
    }
  }

  async updateAccountPasswordByAccountId(accountId: string, passwordHash: string): Promise<void> {
    try {
      await this.prisma.account.update({
        where: { id: accountId },
        data: { password: passwordHash },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to update account password",
        cause,
      });
    }
  }

  async updateUserProfile(
    userId: string,
    input: { name?: string; phone?: string },
  ): Promise<{ id: string; name: string; email: string; phone: string; type: UserType }> {
    try {
      const user = await this.prisma.user.update({
        where: { id: userId },
        data: {
          name: input.name,
          phone: input.phone,
        },
        select: {
          id: true,
          name: true,
          email: true,
          phone: true,
          type: true,
        },
      });
      return {
        ...user,
        type: user.type as UserType,
      };
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to update user profile",
        cause,
      });
    }
  }
}

export function createAuthRepo(prisma: PrismaClient): AuthRepo {
  return new AuthDataRepo(prisma);
}
