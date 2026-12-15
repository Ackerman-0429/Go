-- Apply once to databases created before experiment 3.
ALTER TABLE `user`
  ADD COLUMN verified_email VARCHAR(100) DEFAULT NULL,
  ADD UNIQUE KEY uk_verified_email (verified_email);

CREATE TABLE email_verification (
  email VARCHAR(100) NOT NULL,
  purpose VARCHAR(10) NOT NULL,
  digest CHAR(97) NOT NULL,
  sent_at BIGINT NOT NULL,
  attempts TINYINT UNSIGNED NOT NULL DEFAULT 0,
  PRIMARY KEY (email, purpose)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
