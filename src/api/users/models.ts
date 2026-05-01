import { z } from "zod";
import { ORG_NAME_VALUES, USER_TYPE_VALUES } from "@/types/constants";

export const idSchema = z.string().min(1);
const userTypeSchema = z.enum(USER_TYPE_VALUES);
const orgNameSchema = z.enum(ORG_NAME_VALUES);

export const userIdRequestParamsValidator = z.object({
  userId: idSchema,
});

export const sessionIdRequestParamsValidator = z.object({
  userId: idSchema,
  sessionId: idSchema,
});

export const roleIdRequestParamsValidator = z.object({
  userId: idSchema,
  roleId: idSchema,
});

export const listUsersRequestQueryValidator = z.object({
  q: z.string().min(1).max(100).optional(),
  limit: z.string().optional(),
  offset: z.string().optional(),
});

export const updateUserRequestValidator = z
  .object({
    name: z.string().min(1).max(100).optional(),
    phone: z.string().min(7).max(20).optional(),
    type: userTypeSchema.optional(),
  })
  .refine((value) => Object.keys(value).length > 0, {
    message: "At least one field must be provided",
  });

export const assignUserRolesRequestValidator = z.object({
  roles: z.array(userTypeSchema).min(1),
});

export const setUserDepartmentRequestValidator = z.object({
  department: z.string().min(1).max(100),
});

export const createUserRequestValidator = z.object({
  name: z.string().min(1).max(100),
  email: z
    .email()
    .max(320)
    .transform((value) => value.toLowerCase().trim()),
  phone: z.string().min(7).max(20),
  type: userTypeSchema,
  orgName: orgNameSchema,
  orgId: z.string().min(1).max(100),
  isMale: z.boolean().optional(),
  department: z.string().min(1).max(100).optional(),
  password: z.string().min(8).max(128).optional(),
});

export const createUserAccountRequestValidator = z.object({
  providerId: z.string().min(1).max(50),
  password: z.string().min(8).max(128).optional(),
  scope: z.array(z.string().min(1).max(100)).optional(),
});

export const resetUserPasswordRequestValidator = z
  .object({
    newPassword: z.string().min(8).max(128),
    confirmPassword: z.string().min(1),
  })
  .refine((value) => value.newPassword === value.confirmPassword, {
    path: ["confirmPassword"],
    message: "Passwords do not match",
  });

export type UserIdParams = z.infer<typeof userIdRequestParamsValidator>;
export type SessionIdParams = z.infer<typeof sessionIdRequestParamsValidator>;
export type RoleIdParams = z.infer<typeof roleIdRequestParamsValidator>;
export type ListUsersQuery = z.infer<typeof listUsersRequestQueryValidator>;
export type UpdateUserBody = z.infer<typeof updateUserRequestValidator>;
export type AssignUserRolesBody = z.infer<typeof assignUserRolesRequestValidator>;
export type SetUserDepartmentBody = z.infer<typeof setUserDepartmentRequestValidator>;
export type CreateUserBody = z.infer<typeof createUserRequestValidator>;
export type CreateUserAccountBody = z.infer<typeof createUserAccountRequestValidator>;
export type ResetUserPasswordBody = z.infer<typeof resetUserPasswordRequestValidator>;
