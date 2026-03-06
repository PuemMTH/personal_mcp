-- Add cmd column to track which AI tool/command created each memory
ALTER TABLE memories ADD COLUMN IF NOT EXISTS cmd TEXT;

CREATE INDEX IF NOT EXISTS memories_cmd_idx ON memories (cmd);
