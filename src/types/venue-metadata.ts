export const MEAL_SLOTS = ["breakfast", "lunch", "snacks", "dinner"] as const;
export type MealSlot = (typeof MEAL_SLOTS)[number];

export type VenueMetadata = {
  special_note?: string;
  menu_by_day?: Record<string, Partial<Record<MealSlot, string[]>>>;
};
