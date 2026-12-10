-- +goose Up
CREATE TABLE users(
	id UUID PRIMARY KEY DEFAULT uuidv7(),
	name TEXT,
	email TEXT UNIQUE NOT NULL,
	password TEXT NOT NULL,
	createAt TIMESTAMPZ DEFAULT now(),
	updatedAt TIMESTAMPZ DEFAULT now()
);
-- +goose Down
DROP TABLE users;
