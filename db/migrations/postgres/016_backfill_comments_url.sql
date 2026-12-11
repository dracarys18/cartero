-- +goose Up
-- +goose StatementBegin
UPDATE feed_entries
SET comments_url = 'https://news.ycombinator.com/item?id=' || substring(id from 4)
WHERE comments_url IS NULL
  AND id ~ '^hn_[0-9]+$';
-- +goose StatementEnd
-- +goose StatementBegin
UPDATE feed_entries
SET comments_url = 'https://lobste.rs/s/' || substring(id from 10)
WHERE comments_url IS NULL
  AND id ~ '^lobsters_[a-z0-9]+$';
-- +goose StatementEnd

-- +goose Down
