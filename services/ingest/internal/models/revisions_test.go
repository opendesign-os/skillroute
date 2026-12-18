package models

import "testing"

func TestRevision(t *testing.T) {
	in := RevisionInput{SkillPath: SkillPath{Skill: "acme/billing/refunds"}, Body: Revision{Version: "sha256:1", Channel: "beta", Files: []Edit{{Path: "SKILL.md", Text: "---\nname: refunds\n---\n"}}, Remove: []string{"old.md"}}}
	update := in.Update()
	if update.URI != "skill://acme/billing/refunds" || update.Version != "sha256:1" || update.Channel != "beta" || update.Remove[0] != "old.md" {
		t.Fatalf("Update() = %+v", update)
	}
	if len(update.Files) != 1 || update.Files[0].Path != "SKILL.md" || string(update.Files[0].Data) != "---\nname: refunds\n---\n" {
		t.Fatalf("Update().Files = %+v", update.Files)
	}
}
