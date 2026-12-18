package models

import "github.com/opendesign-os/skillroute/services/ingest/internal/domain"

type Edit struct {
	Path string `json:"path" minLength:"1" doc:"Path of the file relative to the skill directory, such as SKILL.md or references/policy.md; a path that is not in the version adds the file"`
	Text string `json:"text" doc:"Whole new content of the file as UTF-8 text; an empty string makes the file empty"`
}

type Revision struct {
	Version string   `json:"version,omitempty" doc:"Version ID to change, as listed by list-versions; defaults to the version on the stable channel. Versions that are not published need skills.versions.read on the skill"`
	Channel string   `json:"channel,omitempty" default:"stable" doc:"Channel moved to the new version once it is published"`
	Files   []Edit   `json:"files,omitempty" maxItems:"512" doc:"Files to add or replace with new text"`
	Remove  []string `json:"remove,omitempty" maxItems:"512" doc:"Paths of files to delete; SKILL.md cannot be deleted"`
}

type RevisionInput struct {
	SkillPath
	Body Revision
}

func (in RevisionInput) Update() Update {
	files := make([]domain.Entry, len(in.Body.Files))
	for i, edit := range in.Body.Files {
		files[i] = domain.Entry{Path: edit.Path, Data: []byte(edit.Text)}
	}
	return Update{URI: in.URI(), Version: in.Body.Version, Channel: in.Body.Channel, Files: files, Remove: in.Body.Remove}
}
