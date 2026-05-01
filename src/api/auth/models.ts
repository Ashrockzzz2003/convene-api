import { z } from "zod";

export const idSchema = z.string().min(1);
export const emailSchema = z
  .email()
  .max(320)
  .transform((value) => value.toLowerCase().trim());
export const passwordSchema = z.string().min(8).max(128);

export const loginRequestValidator = z.object({
  email: emailSchema,
  password: z.string().min(1),
  rememberMe: z.boolean().optional(),
});

export const logoutRequestValidator = z
  .object({
    allSessions: z.boolean().optional(),
  })
  .optional();

export const refreshRequestValidator = z
  .object({
    refreshToken: z.string().min(1).optional(),
  })
  .optional();

export const forgotPasswordRequestValidator = z.object({
  email: emailSchema,
});

export const resetPasswordRequestValidator = z
  .object({
    token: z.string().min(1),
    password: passwordSchema,
    confirmPassword: z.string().min(1),
  })
  .refine((value) => value.password === value.confirmPassword, {
    path: ["confirmPassword"],
    message: "Passwords do not match",
  });

export const changePasswordRequestValidator = z
  .object({
    currentPassword: z.string().min(1),
    newPassword: passwordSchema,
    confirmPassword: z.string().min(1),
  })
  .refine((value) => value.newPassword === value.confirmPassword, {
    path: ["confirmPassword"],
    message: "Passwords do not match",
  });

export const listRolesQuerySchema = z.object({
  includeDisabled: z.enum(["true", "false"]).optional(),
});

export const updateMeRequestValidator = z
  .object({
    name: z.string().min(1).max(100).optional(),
    phone: z.string().min(7).max(20).optional(),
    avatarUrl: z.url().max(2048).optional(),
  })
  .refine((value) => Object.keys(value).length > 0, {
    message: "At least one field must be provided",
  });

export const userIdParamsSchema = z.object({
  userId: idSchema,
});

export type LoginBody = z.infer<typeof loginRequestValidator>;
export type LogoutBody = z.infer<typeof logoutRequestValidator>;
export type RefreshBody = z.infer<typeof refreshRequestValidator>;
export type ForgotPasswordBody = z.infer<typeof forgotPasswordRequestValidator>;
export type ResetPasswordBody = z.infer<typeof resetPasswordRequestValidator>;
export type ChangePasswordBody = z.infer<typeof changePasswordRequestValidator>;
export type ListRolesQuery = z.infer<typeof listRolesQuerySchema>;
export type UpdateMeBody = z.infer<typeof updateMeRequestValidator>;
