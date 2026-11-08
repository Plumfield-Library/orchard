CREATE UNIQUE INDEX one_active_checkout_per_copy ON checkouts (copy_id)
WHERE
  returned_at IS NULL;
