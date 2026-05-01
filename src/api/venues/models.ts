import { z } from "zod";
import { VERTICALS } from "@/types/constants";
import { MEAL_SLOTS } from "@/types/venue-metadata";

const idSchema = z.string().min(1);
const venueTypeSchema = z.enum(VERTICALS);
const venueMetadataSchema = z.object({
  special_note: z.string().min(1).max(1000).optional(),
  menu_by_day: z
    .record(
      z.string(),
      z.partialRecord(z.enum(MEAL_SLOTS), z.array(z.string().min(1).max(200))),
    )
    .optional(),
});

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
  venueType: venueTypeSchema,
  meta: venueMetadataSchema.optional(),
});

export const updateVenueRequestValidator = z
  .object({
    name: z.string().min(1).max(100).optional(),
    desc: z.string().min(1).max(1000).nullable().optional(),
    venueType: venueTypeSchema.optional(),
    meta: venueMetadataSchema.nullable().optional(),
  })
  .refine((value) => Object.keys(value).length > 0, {
    message: "At least one field must be provided",
  });

export type VenueIdParams = z.infer<typeof venueIdRequestParamsValidator>;
export type ListVenuesQuery = z.infer<typeof listVenuesRequestQueryValidator>;
export type CreateVenueBody = z.infer<typeof createVenueRequestValidator>;
export type UpdateVenueBody = z.infer<typeof updateVenueRequestValidator>;
