-- Names start every word with a capital letter (names.go): "nadra rashad" becomes "Nadra Rashad". New names are saved that way; this
-- fixes the ones saved before. Only the first letter of each word changes, so "McDonald" stays as it is. Email addresses are left alone.
UPDATE users SET display_name = (SELECT string_agg(upper(left(w, 1)) || substr(w, 2), ' ' ORDER BY n) FROM regexp_split_to_table(display_name, ' ') WITH ORDINALITY AS t(w, n))
WHERE display_name ~ '(^| )[[:lower:]]' AND display_name NOT LIKE '%@%';
UPDATE access_invitations SET card_name = (SELECT string_agg(upper(left(w, 1)) || substr(w, 2), ' ' ORDER BY n) FROM regexp_split_to_table(card_name, ' ') WITH ORDINALITY AS t(w, n))
WHERE card_name ~ '(^| )[[:lower:]]' AND card_name NOT LIKE '%@%';
UPDATE access_invitations SET owner_name = (SELECT string_agg(upper(left(w, 1)) || substr(w, 2), ' ' ORDER BY n) FROM regexp_split_to_table(owner_name, ' ') WITH ORDINALITY AS t(w, n))
WHERE owner_name ~ '(^| )[[:lower:]]' AND owner_name NOT LIKE '%@%';
UPDATE users SET first_name = upper(left(first_name, 1)) || substr(first_name, 2) WHERE first_name ~ '^[[:lower:]]';
UPDATE users SET middle_name = upper(left(middle_name, 1)) || substr(middle_name, 2) WHERE middle_name ~ '^[[:lower:]]';
UPDATE users SET last_name = upper(left(last_name, 1)) || substr(last_name, 2) WHERE last_name ~ '^[[:lower:]]';
