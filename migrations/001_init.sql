-- +goose Up
CREATE TABLE surgeon (
	id bigserial PRIMARY KEY,
	"name" text NOT NULL,
	"location" text,
	phone text,
	email text
);

-- +goose Down
DROP TABLE surgeon;
