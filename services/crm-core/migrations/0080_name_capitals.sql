-- Names start every word with a capital letter (names.go): "nadra rashad" becomes "Nadra Rashad". The names copied from accounts are
-- saved that way from now on; this fixes the ones copied before. Email addresses shown in place of a name are left alone.
UPDATE people SET name = (SELECT string_agg(upper(left(w, 1)) || substr(w, 2), ' ' ORDER BY n) FROM regexp_split_to_table(name, ' ') WITH ORDINALITY AS t(w, n))
WHERE name ~ '(^| )[[:lower:]]' AND name NOT LIKE '%@%';
