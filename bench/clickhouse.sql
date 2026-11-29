-- === Подготовка ===
DROP TABLE IF EXISTS events_bench;

CREATE TABLE events_bench (
    event_id   UUID,
    type       LowCardinality(String),
    from_id    Int64,
    to_id      Int64,
    created_at DateTime
) ENGINE = MergeTree
ORDER BY (type, created_at);

INSERT INTO events_bench
SELECT
    generateUUIDv4(),
    if(rand(1) % 10 = 0, 'match.created', 'like.created'),
    toInt64(rand(2) % 50 + 1),
    toInt64(rand(3) % 50 + 1),
    now() - toIntervalSecond(rand(4) % 2592000)
FROM numbers(3000000);

SELECT count() FROM events_bench;

-- === Запросы с DISTINCT (как в postgres.sql) ===
SELECT toDate(created_at) AS day, count(DISTINCT event_id) AS likes
FROM events_bench
WHERE type = 'like.created'
GROUP BY day
ORDER BY day;

SELECT to_id, count(DISTINCT event_id) AS likes_received
FROM events_bench
WHERE type = 'like.created'
GROUP BY to_id
ORDER BY likes_received DESC, to_id
LIMIT 10;

-- === Запрос без DISTINCT (как count(*) ===
SELECT to_id, count() AS likes_received
FROM events_bench
WHERE type = 'like.created'
GROUP BY to_id
ORDER BY likes_received DESC, to_id
LIMIT 10;