-- +goose Up
ALTER TABLE trace_candidates RENAME COLUMN p TO probability;
