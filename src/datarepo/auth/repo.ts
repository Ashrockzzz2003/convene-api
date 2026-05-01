import type { PrismaClient } from "@/generated/client";
import { AppError } from "@/utils/errors";

interface LoginAccountRecord {
  providerId: string;
  password: string | null;
}

export interface LoginUserRecord {
  id: string;
  name: string;
  email: string;
  type: string;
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
  createSession(input: CreateSessionInput): Promise<void>;
}

export class AuthDataRepo implements AuthRepo {
  constructor(private readonly prisma: PrismaClient) {}

  async findUserForLoginByEmail(email: string): Promise<LoginUserRecord | null> {
    try {
      return await this.prisma.user.findUnique({
        where: { email },
        select: {
          id: true,
          name: true,
          email: true,
          type: true,
          accounts: {
            select: {
              providerId: true,
              password: true,
            },
          },
        },
      });
    } catch (cause) {
      throw new AppError("DB_ERROR", {
        message: "Failed to fetch user for login",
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
}

export function createAuthRepo(prisma: PrismaClient): AuthRepo {
  return new AuthDataRepo(prisma);
}
