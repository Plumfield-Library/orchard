ALTER TABLE patrons
ADD CONSTRAINT check_email_case CHECK (email = lower(email));

ALTER TABLE patrons
ADD CONSTRAINT check_email_whitespace CHECK (email = trim(email));
