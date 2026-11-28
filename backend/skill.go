package backend

import "github.com/d3uceY/spriteware/internal/skill"

// SkillText is the SKILL.md as it ships, so Copy SKILL.md has a file to put on
// the clipboard. The window does not write it anywhere: the user saves it in
// whichever folder their client reads.
func (s *MCPService) SkillText() string { return skill.Text() }
