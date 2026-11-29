-- +goose Up
CREATE TABLE chirps (
    id UUID primary key DEFAULT gen_random_uuid(),
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    body TEXT NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) on delete cascade
);

-- +goose Down
DROP TABLE IF EXISTS chirps;
