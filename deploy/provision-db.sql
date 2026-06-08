-- One-time provisioning, run as the postgres superuser.
-- Creates a dedicated role + database for Chorely. Replace <PASSWORD>.
CREATE ROLE chorely LOGIN PASSWORD '<PASSWORD>';
CREATE DATABASE chorely OWNER chorely;
-- The app creates and owns its own schema (DB_SCHEMA, default "chorely") and
-- runs goose migrations on `chorely migrate`.
