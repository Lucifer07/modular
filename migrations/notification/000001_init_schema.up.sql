-- Schema-per-module isolation: only internal/modules/notification may access the `notifications` schema.
CREATE SCHEMA IF NOT EXISTS notifications;
