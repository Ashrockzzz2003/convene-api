import { z } from "zod";

const idSchema = z.string().min(1);

export const venueIdRequestParamsValidator = z.object({
  venueId: idSchema,
});

export const listVenuesRequestQueryValidator = z.object({
  q: z.string().min(1).max(100).optional(),
  limit: z.string().optional(),
  offset: z.string().optional(),
});

export const createVenueRequestValidator = z.object({
  name: z.string().min(1).max(100),
  desc: z.string().min(1).max(1000).optional(),
  venueType: z.string().min(1).max(50),
  meta: z.record(z.string(), z.unknown()).optional(),
});

export const updateVenueRequestValidator = z
  .object({
    name: z.string().min(1).max(100).optional(),
    desc: z.string().min(1).max(1000).nullable().optional(),
    venueType: z.string().min(1).max(50).optional(),
    meta: z.record(z.string(), z.unknown()).nullable().optional(),
  })
  .refine((value) => Object.keys(value).length > 0, {
    message: "At least one field must be provided",
  });

export type VenueIdParams = z.infer<typeof venueIdRequestParamsValidator>;
export type ListVenuesQuery = z.infer<typeof listVenuesRequestQueryValidator>;
export type CreateVenueBody = z.infer<typeof createVenueRequestValidator>;
export type UpdateVenueBody = z.infer<typeof updateVenueRequestValidator>;
