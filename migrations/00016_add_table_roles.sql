-- +goose Up
-- +goose StatementBegin
CREATE TYPE permission AS ENUM (
    'manage_users',
    'manage_seasons'
);

CREATE TABLE roles (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL
);

INSERT INTO roles (name) VALUES
    ('Admin'),
    ('Registrar'),
    ('Referee');

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id),
    permission permission NOT NULL
);

INSERT INTO role_permissions VALUES 
    ((SELECT id FROM roles WHERE name = 'Admin'), 'manage_users'),
    ((SELECT id FROM roles WHERE name = 'Admin'), 'manage_seasons'),
    ((SELECT id FROM roles WHERE name = 'Registrar'), 'manage_users'),
    ((SELECT id FROM roles WHERE name = 'Referee'), 'manage_seasons');

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users(id),
    role_id UUID NOT NULL REFERENCES roles(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_roles;

DROP TABLE IF EXISTS role_permissions;

DROP TABLE IF EXISTS roles;

DROP TYPE IF EXISTS permissions;
-- +goose StatementEnd
