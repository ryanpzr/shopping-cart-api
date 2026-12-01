-- Demo admin for the guided web demo (web/). Admins cannot be created through the API,
-- so compose runs this once after the schema exists. Idempotent: safe to run on every `up`.
-- Local demo credentials only (documented in the README): demo-admin@example.com / Demo-admin-pass1!
INSERT INTO users (name, email, password_hash, role)
VALUES ('Demo Admin', 'demo-admin@example.com', '$2a$10$JdgYJYNbExz6JauUC/lzKe9U4itAn9XYcJQdZg70lF369fOC.tyqS', 'admin')
ON CONFLICT (email) DO NOTHING;
