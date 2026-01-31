-- Create application database
CREATE DATABASE app_db;

-- Create error logging database
CREATE DATABASE error_log_db;

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE app_db TO postgres;
GRANT ALL PRIVILEGES ON DATABASE error_log_db TO postgres;
