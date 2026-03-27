CREATE TABLE IF NOT EXISTS items (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    description VARCHAR(255)
);

INSERT INTO items (name, description) VALUES
    ('Docker', 'Container platform'),
    ('Go', 'Systems programming language'),
    ('PostgreSQL', 'Open source relational database'),
    ('Sammy Alawar', 'Author');