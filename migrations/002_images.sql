-- +goose Up
ALTER TABLE surgeon ADD COLUMN photo text;

CREATE TABLE surgery_example (
	surgeon bigint NOT NULL REFERENCES surgeon(id),
	"before" text,
	"after" text NOT NULL
);

-- +goose Down
DROP TABLE surgery_example;
ALTER TABLE surgeon DROP COLUMN photo;
