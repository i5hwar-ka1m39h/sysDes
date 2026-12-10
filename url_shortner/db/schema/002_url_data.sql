-- +goose Up 
CREATE TABLE url_data(
	id UUID PRIMARY KEY DEFAULT uuidv7(),
	original_url TEXT NOT NULL,
	short TEXT UNIQUE NOT NULL,
	visits BIGINT DEFAULT 0,
	owner UUID NOT NULL REFERENCES users(id)
ON DELETE CASCADE,
	expireIn INT DEFAULT 30,
	createAt TIMESTAMPZ DEFAULT now(),
	updatedAt TIMESTAMPZ DEFAULT now()
);
-- +goose Down
DROP TABLE url_data;
