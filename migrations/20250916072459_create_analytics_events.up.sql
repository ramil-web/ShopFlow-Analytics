CREATE DATABASE IF NOT EXISTS analytics;

CREATE TABLE IF NOT EXISTS analytics.events
(
    type String,
    user_id String,
    payload String,
    received_at DateTime64(3)
    )
    ENGINE = MergeTree()
    PARTITION BY toYYYYMM(received_at)
    ORDER BY (type, received_at);
