-- Schema-per-module isolation: only internal/modules/user may access the `users` schema.
CREATE SCHEMA IF NOT EXISTS users;
