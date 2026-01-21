-- Down migration for initial schema
-- This will drop all tables in reverse order to avoid foreign key constraints

-- Drop triggers first
DROP TRIGGER IF EXISTS update_tasks_modified_at ON tasks;
DROP TRIGGER IF EXISTS update_projects_modified_at ON projects;
DROP TRIGGER IF EXISTS update_sections_modified_at ON sections;
DROP TRIGGER IF EXISTS update_tags_modified_at ON tags;
DROP TRIGGER IF EXISTS update_custom_fields_modified_at ON custom_fields;
DROP TRIGGER IF EXISTS update_custom_types_modified_at ON custom_types;
DROP TRIGGER IF EXISTS update_task_custom_field_values_modified_at ON task_custom_field_values;

-- Drop function
DROP FUNCTION IF EXISTS update_modified_at_column();

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS task_likes;
DROP TABLE IF EXISTS task_dependencies;
DROP TABLE IF EXISTS task_followers;
DROP TABLE IF EXISTS task_tags;
DROP TABLE IF EXISTS task_projects;
DROP TABLE IF EXISTS task_custom_field_values;
DROP TABLE IF EXISTS external_data;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS custom_fields;
DROP TABLE IF EXISTS custom_types;
DROP TABLE IF EXISTS sections;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS users;

-- Drop extension (optional, as it might be used by other databases)
-- DROP EXTENSION IF EXISTS "uuid-ossp";