-- Allow the same user on multiple mandatory stages (e.g. platform admin).
DROP INDEX IF EXISTS "public"."approval_assignee__case_id__user_id__uidx";
CREATE UNIQUE INDEX "approval_assignee__case_id__optional_user__uidx"
  ON "public"."approval_assignee" ("case_id", "user_id")
  WHERE ((user_id IS NOT NULL) AND (kind = 'OPTIONAL'::text));
