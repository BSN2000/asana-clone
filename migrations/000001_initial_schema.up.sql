-- Initial database schema migration for Asana API replica
-- Based on Asana OpenAPI specification and REST API reference

-- Enable UUID extension for generating unique identifiers
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================================
-- CORE ENTITIES (ordered by dependency)
-- ============================================================================

-- Users table - represents Asana user accounts
CREATE TABLE IF NOT EXISTS users (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'user' CHECK (resource_type = 'user'),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Workspaces table - highest level organizational unit
CREATE TABLE IF NOT EXISTS workspaces (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'workspace' CHECK (resource_type = 'workspace'),
    name VARCHAR(255) NOT NULL,
    is_organization BOOLEAN NOT NULL DEFAULT FALSE,
    email_domains TEXT DEFAULT '[]', -- JSON array stored as text
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Teams table - groups within organizations
CREATE TABLE IF NOT EXISTS teams (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'team' CHECK (resource_type = 'team'),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    html_description TEXT,
    workspace_gid VARCHAR(255) NOT NULL REFERENCES workspaces(gid) ON DELETE CASCADE,
    organization_gid VARCHAR(255) REFERENCES workspaces(gid),
    visibility VARCHAR(50) DEFAULT 'secret' CHECK (visibility IN ('secret', 'request_to_join', 'public')),
    edit_team_name_or_description_access_level VARCHAR(50) DEFAULT 'all_team_members',
    edit_team_visibility_or_trash_team_access_level VARCHAR(50) DEFAULT 'all_team_members',
    member_invite_management_access_level VARCHAR(50) DEFAULT 'all_team_members',
    guest_invite_management_access_level VARCHAR(50) DEFAULT 'all_team_members',
    join_request_management_access_level VARCHAR(50) DEFAULT 'all_team_members',
    team_member_removal_access_level VARCHAR(50) DEFAULT 'all_team_members',
    team_content_management_access_level VARCHAR(50) DEFAULT 'no_restriction',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Team memberships table
CREATE TABLE IF NOT EXISTS team_memberships (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'team_membership' CHECK (resource_type = 'team_membership'),
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    team_gid VARCHAR(255) NOT NULL REFERENCES teams(gid) ON DELETE CASCADE,
    is_guest BOOLEAN NOT NULL DEFAULT FALSE,
    is_limited_access BOOLEAN NOT NULL DEFAULT FALSE,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(user_gid, team_gid)
);

-- User Task Lists table - represents "My Tasks" for each user in a workspace
CREATE TABLE IF NOT EXISTS user_task_lists (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'user_task_list' CHECK (resource_type = 'user_task_list'),
    name VARCHAR(255),
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    workspace_gid VARCHAR(255) NOT NULL REFERENCES workspaces(gid) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(user_gid, workspace_gid)
);

-- ============================================================================
-- PROJECT ENTITIES
-- ============================================================================

-- Projects table - represents lists or boards of tasks
CREATE TABLE IF NOT EXISTS projects (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'project' CHECK (resource_type = 'project'),
    name VARCHAR(255) NOT NULL,
    owner_gid VARCHAR(255) REFERENCES users(gid),
    current_status_color VARCHAR(50),
    current_status_text TEXT,
    current_status_author_gid VARCHAR(255) REFERENCES users(gid),
    current_status_created_at TIMESTAMP WITH TIME ZONE,
    current_status_created_by_gid VARCHAR(255) REFERENCES users(gid),
    current_status_modified_at TIMESTAMP WITH TIME ZONE,
    due_date DATE,
    start_on DATE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    archived BOOLEAN NOT NULL DEFAULT FALSE,
    public BOOLEAN NOT NULL DEFAULT FALSE,
    notes TEXT,
    html_notes TEXT,
    color VARCHAR(50),
    workspace_gid VARCHAR(255) NOT NULL REFERENCES workspaces(gid) ON DELETE CASCADE,
    icon VARCHAR(255),
    permalink_url TEXT,
    team_gid VARCHAR(255) REFERENCES teams(gid),
    layout VARCHAR(50),
    default_view VARCHAR(50)
);

-- Sections table - subdivisions within projects
CREATE TABLE IF NOT EXISTS sections (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'section' CHECK (resource_type = 'section'),
    name VARCHAR(255) NOT NULL,
    project_gid VARCHAR(255) NOT NULL REFERENCES projects(gid) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Tags table - labels that can be attached to tasks
CREATE TABLE IF NOT EXISTS tags (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'tag' CHECK (resource_type = 'tag'),
    name VARCHAR(255) NOT NULL,
    workspace_gid VARCHAR(255) NOT NULL REFERENCES workspaces(gid) ON DELETE CASCADE,
    color VARCHAR(50),
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Custom types table - defines custom task types
CREATE TABLE IF NOT EXISTS custom_types (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'custom_type' CHECK (resource_type = 'custom_type'),
    name VARCHAR(255) NOT NULL,
    workspace_gid VARCHAR(255) NOT NULL REFERENCES workspaces(gid) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Custom fields table - defines custom field metadata
CREATE TABLE IF NOT EXISTS custom_fields (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'custom_field' CHECK (resource_type = 'custom_field'),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    workspace_gid VARCHAR(255) REFERENCES workspaces(gid) ON DELETE CASCADE,
    project_gid VARCHAR(255) REFERENCES projects(gid) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    enum_options JSONB -- For enum type custom fields
);

-- ============================================================================
-- TASK ENTITY AND RELATIONSHIPS
-- ============================================================================

-- Tasks table - the core entity representing work items
CREATE TABLE IF NOT EXISTS tasks (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'task' CHECK (resource_type = 'task'),
    name VARCHAR(255) NOT NULL,
    resource_subtype VARCHAR(50) NOT NULL DEFAULT 'default_task' CHECK (resource_subtype IN ('default_task', 'milestone', 'approval')),
    created_by_gid VARCHAR(255) REFERENCES users(gid),

    -- Approval and completion
    approval_status VARCHAR(50) CHECK (approval_status IN ('pending', 'approved', 'rejected', 'changes_requested')),
    completed BOOLEAN NOT NULL DEFAULT FALSE,
    completed_at TIMESTAMP WITH TIME ZONE,
    completed_by_gid VARCHAR(255) REFERENCES users(gid),

    -- Assignment
    assignee_gid VARCHAR(255) REFERENCES users(gid),
    assignee_status VARCHAR(50) CHECK (assignee_status IN ('today', 'upcoming', 'later', 'new', 'inbox')),
    assigned_by_gid VARCHAR(255) REFERENCES users(gid),
    assignee_section_gid VARCHAR(255) REFERENCES sections(gid),

    -- Content
    notes TEXT,
    html_notes TEXT,

    -- Relationships
    parent_gid VARCHAR(255) REFERENCES tasks(gid), -- For subtasks
    workspace_gid VARCHAR(255) REFERENCES workspaces(gid),

    -- Custom fields
    custom_type_gid VARCHAR(255) REFERENCES custom_types(gid),
    custom_type_status_option_gid VARCHAR(255), -- References custom type status options

    -- External data
    external_gid VARCHAR(255),
    external_data TEXT,

    -- Social features
    liked BOOLEAN NOT NULL DEFAULT FALSE,
    num_likes INTEGER NOT NULL DEFAULT 0,
    hearted BOOLEAN NOT NULL DEFAULT FALSE,
    num_hearts INTEGER NOT NULL DEFAULT 0,

    -- Metadata
    num_subtasks INTEGER NOT NULL DEFAULT 0,
    is_rendered_as_separator BOOLEAN NOT NULL DEFAULT FALSE,
    actual_time_minutes DECIMAL(10,2),
    permalink_url TEXT,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    -- Dates
    due_at TIMESTAMP WITH TIME ZONE,
    due_on DATE,
    start_at TIMESTAMP WITH TIME ZONE,
    start_on DATE
);

-- ============================================================================
-- MANY-TO-MANY RELATIONSHIPS
-- ============================================================================

-- Task-Project relationships (many-to-many)
CREATE TABLE IF NOT EXISTS task_projects (
    task_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    project_gid VARCHAR(255) NOT NULL REFERENCES projects(gid) ON DELETE CASCADE,
    section_gid VARCHAR(255) REFERENCES sections(gid), -- Optional section within project
    PRIMARY KEY (task_gid, project_gid)
);

-- Task-Tag relationships (many-to-many)
CREATE TABLE IF NOT EXISTS task_tags (
    task_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    tag_gid VARCHAR(255) NOT NULL REFERENCES tags(gid) ON DELETE CASCADE,
    PRIMARY KEY (task_gid, tag_gid)
);

-- Task-Followers relationships (many-to-many)
CREATE TABLE IF NOT EXISTS task_followers (
    task_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    PRIMARY KEY (task_gid, user_gid)
);

-- Task Dependencies (many-to-many)
CREATE TABLE IF NOT EXISTS task_dependencies (
    task_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    dependency_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    PRIMARY KEY (task_gid, dependency_gid),
    CHECK (task_gid != dependency_gid) -- Prevent self-dependency
);

-- Task Likes (many-to-many with user info)
CREATE TABLE IF NOT EXISTS task_likes (
    task_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    PRIMARY KEY (task_gid, user_gid)
);

-- ============================================================================
-- PROJECT RELATIONSHIPS
-- ============================================================================

-- Project-Followers relationships (many-to-many)
CREATE TABLE IF NOT EXISTS project_followers (
    project_gid VARCHAR(255) NOT NULL REFERENCES projects(gid) ON DELETE CASCADE,
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    PRIMARY KEY (project_gid, user_gid)
);

-- Project-Tags relationships (many-to-many)
CREATE TABLE IF NOT EXISTS project_tags (
    project_gid VARCHAR(255) NOT NULL REFERENCES projects(gid) ON DELETE CASCADE,
    tag_gid VARCHAR(255) NOT NULL REFERENCES tags(gid) ON DELETE CASCADE,
    PRIMARY KEY (project_gid, tag_gid)
);

-- Tag-Followers relationships (many-to-many)
CREATE TABLE IF NOT EXISTS tag_followers (
    tag_gid VARCHAR(255) NOT NULL REFERENCES tags(gid) ON DELETE CASCADE,
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    PRIMARY KEY (tag_gid, user_gid)
);

-- Workspace-Users relationships (many-to-many)
CREATE TABLE IF NOT EXISTS workspace_users (
    workspace_gid VARCHAR(255) NOT NULL REFERENCES workspaces(gid) ON DELETE CASCADE,
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    PRIMARY KEY (workspace_gid, user_gid)
);

-- Project memberships table
CREATE TABLE IF NOT EXISTS project_memberships (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'project_membership' CHECK (resource_type = 'project_membership'),
    user_gid VARCHAR(255) NOT NULL REFERENCES users(gid) ON DELETE CASCADE,
    project_gid VARCHAR(255) NOT NULL REFERENCES projects(gid) ON DELETE CASCADE,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    UNIQUE(user_gid, project_gid)
);

-- Project status updates table
CREATE TABLE IF NOT EXISTS project_status_updates (
    gid VARCHAR(255) PRIMARY KEY,
    resource_type VARCHAR(50) NOT NULL DEFAULT 'project_status' CHECK (resource_type = 'project_status'),
    title VARCHAR(255) NOT NULL,
    text TEXT,
    html_text TEXT,
    color VARCHAR(50) CHECK (color IN ('green', 'yellow', 'red', 'blue', 'complete', 'at_risk', 'on_track', 'off_track', 'on_hold', 'achieved', 'partial', 'missed', 'dropped')),
    project_gid VARCHAR(255) NOT NULL REFERENCES projects(gid) ON DELETE CASCADE,
    author_gid VARCHAR(255) REFERENCES users(gid),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- ============================================================================
-- CUSTOM FIELD VALUES
-- ============================================================================

-- Task Custom Field Values (stores actual values for custom fields on tasks)
CREATE TABLE IF NOT EXISTS task_custom_field_values (
    task_gid VARCHAR(255) NOT NULL REFERENCES tasks(gid) ON DELETE CASCADE,
    custom_field_gid VARCHAR(255) NOT NULL REFERENCES custom_fields(gid) ON DELETE CASCADE,
    text_value TEXT,           -- For text type fields
    number_value DECIMAL,      -- For number type fields
    enum_value VARCHAR(255),   -- For enum type fields (references enum_option)
    date_value DATE,           -- For date type fields
    boolean_value BOOLEAN,     -- For boolean type fields
    multi_enum_values JSONB,   -- For multi-enum type fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    PRIMARY KEY (task_gid, custom_field_gid)
);

-- ============================================================================
-- EXTERNAL DATA STORAGE
-- ============================================================================

-- External data table for storing app-specific metadata
CREATE TABLE IF NOT EXISTS external_data (
    gid VARCHAR(255) PRIMARY KEY,
    data TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- ============================================================================
-- INDEXES FOR PERFORMANCE
-- ============================================================================

-- Task indexes for common queries
CREATE INDEX IF NOT EXISTS idx_tasks_workspace_gid ON tasks(workspace_gid);
CREATE INDEX IF NOT EXISTS idx_tasks_assignee_gid ON tasks(assignee_gid);
CREATE INDEX IF NOT EXISTS idx_tasks_parent_gid ON tasks(parent_gid);
CREATE INDEX IF NOT EXISTS idx_tasks_completed ON tasks(completed);
CREATE INDEX IF NOT EXISTS idx_tasks_due_on ON tasks(due_on);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_tasks_modified_at ON tasks(modified_at);

-- Project indexes
CREATE INDEX IF NOT EXISTS idx_projects_workspace_gid ON projects(workspace_gid);
CREATE INDEX IF NOT EXISTS idx_projects_archived ON projects(archived);
CREATE INDEX IF NOT EXISTS idx_projects_owner_gid ON projects(owner_gid);
CREATE INDEX IF NOT EXISTS idx_projects_team_gid ON projects(team_gid);

-- Team indexes
CREATE INDEX IF NOT EXISTS idx_teams_workspace_gid ON teams(workspace_gid);
CREATE INDEX IF NOT EXISTS idx_teams_organization_gid ON teams(organization_gid);

-- Team membership indexes
CREATE INDEX IF NOT EXISTS idx_team_memberships_user_gid ON team_memberships(user_gid);
CREATE INDEX IF NOT EXISTS idx_team_memberships_team_gid ON team_memberships(team_gid);

-- Project relationship indexes
CREATE INDEX IF NOT EXISTS idx_project_followers_project_gid ON project_followers(project_gid);
CREATE INDEX IF NOT EXISTS idx_project_followers_user_gid ON project_followers(user_gid);
CREATE INDEX IF NOT EXISTS idx_project_tags_project_gid ON project_tags(project_gid);
CREATE INDEX IF NOT EXISTS idx_project_tags_tag_gid ON project_tags(tag_gid);

-- Tag relationship indexes
CREATE INDEX IF NOT EXISTS idx_tag_followers_tag_gid ON tag_followers(tag_gid);
CREATE INDEX IF NOT EXISTS idx_tag_followers_user_gid ON tag_followers(user_gid);

-- Section indexes
CREATE INDEX IF NOT EXISTS idx_sections_project_gid ON sections(project_gid);

-- Tag indexes
CREATE INDEX IF NOT EXISTS idx_tags_workspace_gid ON tags(workspace_gid);

-- Custom field indexes
CREATE INDEX IF NOT EXISTS idx_custom_fields_project_gid ON custom_fields(project_gid);
CREATE INDEX IF NOT EXISTS idx_custom_fields_workspace_gid ON custom_fields(workspace_gid);

-- Workspace-User relationship indexes
CREATE INDEX IF NOT EXISTS idx_workspace_users_workspace_gid ON workspace_users(workspace_gid);
CREATE INDEX IF NOT EXISTS idx_workspace_users_user_gid ON workspace_users(user_gid);

-- Project membership indexes
CREATE INDEX IF NOT EXISTS idx_project_memberships_project_gid ON project_memberships(project_gid);
CREATE INDEX IF NOT EXISTS idx_project_memberships_user_gid ON project_memberships(user_gid);

-- Project status update indexes
CREATE INDEX IF NOT EXISTS idx_project_status_updates_project_gid ON project_status_updates(project_gid);

-- Relationship indexes for performance
CREATE INDEX IF NOT EXISTS idx_task_projects_task_gid ON task_projects(task_gid);
CREATE INDEX IF NOT EXISTS idx_task_projects_project_gid ON task_projects(project_gid);

CREATE INDEX IF NOT EXISTS idx_task_tags_task_gid ON task_tags(task_gid);
CREATE INDEX IF NOT EXISTS idx_task_tags_tag_gid ON task_tags(tag_gid);

CREATE INDEX IF NOT EXISTS idx_task_followers_task_gid ON task_followers(task_gid);
CREATE INDEX IF NOT EXISTS idx_task_followers_user_gid ON task_followers(user_gid);

CREATE INDEX IF NOT EXISTS idx_task_dependencies_task_gid ON task_dependencies(task_gid);
CREATE INDEX IF NOT EXISTS idx_task_dependencies_dependency_gid ON task_dependencies(dependency_gid);

CREATE INDEX IF NOT EXISTS idx_task_likes_task_gid ON task_likes(task_gid);
CREATE INDEX IF NOT EXISTS idx_task_likes_user_gid ON task_likes(user_gid);

-- ============================================================================
-- TRIGGERS FOR AUTO-UPDATE MODIFIED_AT
-- ============================================================================

-- Function to update modified_at timestamp
CREATE OR REPLACE FUNCTION update_modified_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.modified_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Drop existing triggers if they exist, then create them
DROP TRIGGER IF EXISTS update_tasks_modified_at ON tasks;
DROP TRIGGER IF EXISTS update_projects_modified_at ON projects;
DROP TRIGGER IF EXISTS update_sections_modified_at ON sections;
DROP TRIGGER IF EXISTS update_tags_modified_at ON tags;
DROP TRIGGER IF EXISTS update_teams_modified_at ON teams;
DROP TRIGGER IF EXISTS update_team_memberships_modified_at ON team_memberships;
DROP TRIGGER IF EXISTS update_custom_fields_modified_at ON custom_fields;
DROP TRIGGER IF EXISTS update_custom_types_modified_at ON custom_types;
DROP TRIGGER IF EXISTS update_task_custom_field_values_modified_at ON task_custom_field_values;
DROP TRIGGER IF EXISTS update_workspaces_modified_at ON workspaces;
DROP TRIGGER IF EXISTS update_users_modified_at ON users;

CREATE TRIGGER update_tasks_modified_at BEFORE UPDATE ON tasks FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_projects_modified_at BEFORE UPDATE ON projects FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_sections_modified_at BEFORE UPDATE ON sections FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_tags_modified_at BEFORE UPDATE ON tags FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_teams_modified_at BEFORE UPDATE ON teams FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_team_memberships_modified_at BEFORE UPDATE ON team_memberships FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_custom_fields_modified_at BEFORE UPDATE ON custom_fields FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_custom_types_modified_at BEFORE UPDATE ON custom_types FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_task_custom_field_values_modified_at BEFORE UPDATE ON task_custom_field_values FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_workspaces_modified_at BEFORE UPDATE ON workspaces FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();
CREATE TRIGGER update_users_modified_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_modified_at_column();

-- ============================================================================
-- INITIAL DATA (REQUIRED FOR TESTING)
-- ============================================================================

-- Insert a default workspace for development (required for task creation tests)
INSERT INTO workspaces (gid, resource_type, name, is_organization, email_domains)
VALUES ('workspace_1', 'workspace', 'Default Workspace', false, '[]')
ON CONFLICT (gid) DO NOTHING;

-- Insert a system user for created_by references
INSERT INTO users (gid, resource_type, name, email)
VALUES ('user_system', 'user', 'System User', 'system@asana.local')
ON CONFLICT (gid) DO NOTHING;

-- Insert a test user
INSERT INTO users (gid, resource_type, name, email)
VALUES ('user_test', 'user', 'Test User', 'test@asana.local')
ON CONFLICT (gid) DO NOTHING;

-- Insert a default team for the workspace
INSERT INTO teams (gid, resource_type, name, description, workspace_gid, organization_gid, visibility)
VALUES ('team_1', 'team', 'Engineering Team', 'Default engineering team', 'workspace_1', 'workspace_1', 'public')
ON CONFLICT (gid) DO NOTHING;

-- Add test user to the team
INSERT INTO team_memberships (gid, resource_type, user_gid, team_gid, is_admin)
VALUES ('membership_1', 'team_membership', 'user_test', 'team_1', true)
ON CONFLICT (user_gid, team_gid) DO NOTHING;

-- Create user task lists for test users
INSERT INTO user_task_lists (gid, resource_type, name, user_gid, workspace_gid)
VALUES ('user_task_list_system', 'user_task_list', 'My Tasks', 'user_system', 'workspace_1')
ON CONFLICT (user_gid, workspace_gid) DO NOTHING;

INSERT INTO user_task_lists (gid, resource_type, name, user_gid, workspace_gid)
VALUES ('user_task_list_test', 'user_task_list', 'My Tasks', 'user_test', 'workspace_1')
ON CONFLICT (user_gid, workspace_gid) DO NOTHING;

-- Create a default project for testing
INSERT INTO projects (gid, resource_type, name, workspace_gid, archived, public)
VALUES ('project_1', 'project', 'Test Project', 'workspace_1', false, true)
ON CONFLICT (gid) DO NOTHING;

-- Create a default section in the test project
INSERT INTO sections (gid, resource_type, name, project_gid)
VALUES ('section_1', 'section', 'To Do', 'project_1')
ON CONFLICT (gid) DO NOTHING;

-- Create a default tag for testing
INSERT INTO tags (gid, resource_type, name, workspace_gid, color)
VALUES ('tag_1', 'tag', 'Priority', 'workspace_1', 'red')
ON CONFLICT (gid) DO NOTHING;

-- Add users to the default workspace
INSERT INTO workspace_users (workspace_gid, user_gid, is_admin)
VALUES ('workspace_1', 'user_system', true)
ON CONFLICT (workspace_gid, user_gid) DO NOTHING;

INSERT INTO workspace_users (workspace_gid, user_gid, is_admin)
VALUES ('workspace_1', 'user_test', false)
ON CONFLICT (workspace_gid, user_gid) DO NOTHING;

-- Create a default custom field for testing
INSERT INTO custom_fields (gid, resource_type, name, type, workspace_gid)
VALUES ('custom_field_1', 'custom_field', 'Status', 'enum', 'workspace_1')
ON CONFLICT (gid) DO NOTHING;
