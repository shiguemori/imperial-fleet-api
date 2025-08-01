-- Imperial Fleet Database Initialization Script

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_stat_statements";

-- Create custom types
DO $$ BEGIN
CREATE TYPE user_rank AS ENUM ('admiral', 'captain', 'commander', 'lieutenant', 'ensign');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
CREATE TYPE spaceship_status AS ENUM ('operational', 'maintenance', 'damaged', 'destroyed', 'decommissioned');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create function for updating updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
RETURN NEW;
END;
$$ language 'plpgsql';

-- Create backup function
CREATE OR REPLACE FUNCTION create_fleet_backup()
RETURNS TEXT AS $$
DECLARE
backup_name TEXT;
BEGIN
    backup_name := 'fleet_backup_' || to_char(CURRENT_TIMESTAMP, 'YYYY_MM_DD_HH24_MI_SS');

    -- This would typically call pg_dump, but for demo purposes we'll just return the name
RETURN backup_name;
END;
$$ LANGUAGE plpgsql;

-- Note: Tables will be created by GORM auto-migration
-- Indexes and triggers will be added after tables are created

COMMIT;

