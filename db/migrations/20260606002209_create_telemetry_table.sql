-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS telemetry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id VARCHAR,
    temperature FLOAT,
    humidity FLOAT,
    ts TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE telemetry;
-- +goose StatementEnd
