DROP TABLE IF EXISTS events_bench;

CREATE TABLE events_bench (
    event_id   UUID,
    type       TEXT,
    from_id    BIGINT,
    to_id      BIGINT,
    created_at TIMESTAMPTZ
);

INSERT INTO events_bench
SELECT gen_random_uuid(), t, f, (f + d) % 50 + 1, now() - random() * interval '30 days'
FROM (
    SELECT floor(random() * 50)::bigint + 1 AS f,
           floor(random() * 49)::bigint AS d,
           CASE WHEN random() < 0.1 THEN 'match.created' ELSE 'like.created' END AS t
    FROM generate_series(1, 3000000)
) AS s;

ANALYZE events_bench;

SELECT count(*) FROM events_bench;

\timing on

SELECT created_at::date AS day, count(DISTINCT event_id) AS likes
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
