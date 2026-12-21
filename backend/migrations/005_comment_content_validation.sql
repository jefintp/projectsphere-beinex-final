ALTER TABLE "comments"
    ALTER COLUMN "content" TYPE VARCHAR(5000);

ALTER TABLE "comments"
    ADD CONSTRAINT "ck_comments_content"
    CHECK (char_length(btrim("content")) BETWEEN 1 AND 5000);
