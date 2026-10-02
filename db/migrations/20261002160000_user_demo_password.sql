-- Mark accounts provisioned via temporary demo_password staff create.

ALTER TABLE "public"."user"
  ADD COLUMN "demo_password" boolean NOT NULL DEFAULT false;
