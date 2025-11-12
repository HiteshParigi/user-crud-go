-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    dob TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index on id for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_id ON users(id);

-- Sample data (optional - remove if not needed)
-- INSERT INTO users (name, dob) VALUES
--     ('John Doe', '1990-01-15'),
--     ('Jane Smith', '1985-05-20');
