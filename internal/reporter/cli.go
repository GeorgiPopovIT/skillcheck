// Copyright Mondoo, Inc. 2026
// SPDX-License-Identifier: Apache-2.0

package reporter

import (
	"fmt"
	"io"
	"strings"

	"go.mondoo.com/skillcheck/internal/ui"
)

// CLIReporter writes scan results as terminal output, colored when Writer is a
// terminal and NoColor is unset.
type CLIReporter struct {
	Writer  io.Writer
	NoColor bool
	Verbose bool

	styles *ui.Styles
}

func (r *CLIReporter) Report(result *ScanResult) error {
	if len(result.Agents) == 0 {
		fmt.Fprintln(r.Writer, "No AI agents detected.")
		return nil
	}

	fmt.Fprintf(r.Writer, "Detected %d agent(s)\n\n", len(result.Agents))

	for i := range result.Agents {
		r.printAgent(&result.Agents[i])
	}

	// Summary
	fmt.Fprintln(r.Writer, strings.Repeat("─", 60))
	fmt.Fprintf(r.Writer, "Summary: %d skill(s), %d plugin(s), %d MCP server(s)\n",
		result.TotalSkills(), result.TotalPlugins(), result.TotalMCPServers())
	if n := result.SkillsWithSpecFindings(); n > 0 {
		fmt.Fprintf(r.Writer, "%s %d skill(s) do not follow the Agent Skills specification (https://agentskills.io/specification)\n",
			r.st().Warn.Render("!"), n)
	}

	if result.HasCriticalOrHigh() {
		fmt.Fprintln(r.Writer, r.st().Bad.Render("FAIL")+" — critical or high-risk findings detected")
	} else {
		fmt.Fprintln(r.Writer, r.st().OK.Render("PASS")+" — no critical or high-risk findings")
	}

	return nil
}

func (r *CLIReporter) printAgent(agent *AgentResult) {
	st := r.st()
	fmt.Fprintf(r.Writer, "%s %s\n", st.Accent.Render("●"), st.Bold.Render(agent.Platform))
	fmt.Fprintf(r.Writer, "  %s\n", st.Dim.Render(agent.ConfigPath))

	r.printSkills(agent.Skills)
	r.printPlugins(agent.Plugins)
	r.printMCPServers(agent.MCPServers)
	r.printRules(agent.Rules)

	fmt.Fprintln(r.Writer)
}

// shortHash renders the first 12 characters of a hash, dimmed and prefixed
// with a space, or nothing when there is no hash.
func (r *CLIReporter) shortHash(hash string) string {
	if hash == "" {
		return ""
	}
	return " " + r.st().Dim.Render(hash[:12])
}

func (r *CLIReporter) printSkills(skills []SkillResult) {
	if len(skills) == 0 {
		return
	}
	st := r.st()
	fmt.Fprintf(r.Writer, "  Skills (%d):\n", len(skills))
	for _, skill := range skills {
		affected := skill.Status == "affected"
		icon := st.OK.Render("✓")
		if affected {
			icon = r.severityIcon(skill.TopSeverity)
		}
		fmt.Fprintf(r.Writer, "    %s %s%s\n", icon, skill.Name, r.shortHash(skill.Hash))

		if affected {
			fmt.Fprintf(r.Writer, "      %s %s\n", r.severityBadge(skill.TopSeverity), skill.Summary)
		}
		if skill.URL != "" && (affected || r.Verbose) {
			fmt.Fprintf(r.Writer, "      %s\n", st.Dim.Render(skill.URL))
		}
		for _, f := range skill.Spec {
			label := f.Severity
			if f.Warning {
				label = "warning"
			}
			fmt.Fprintf(r.Writer, "      %s %s %s\n",
				st.Warn.Render("spec"), f.Title, st.Dim.Render("("+label+")"))
		}
	}
}

func (r *CLIReporter) printPlugins(plugins []PluginResult) {
	if len(plugins) == 0 {
		return
	}
	st := r.st()
	fmt.Fprintf(r.Writer, "  Plugins (%d):\n", len(plugins))
	for _, p := range plugins {
		enabled := st.OK.Render("✓")
		if !p.Enabled {
			enabled = st.Dim.Render("○")
		}
		ver := ""
		if p.Version != "" {
			ver = " v" + p.Version
		}
		fmt.Fprintf(r.Writer, "    %s %s%s\n", enabled, p.Name, ver)
	}
}

func (r *CLIReporter) printMCPServers(servers []MCPServerResult) {
	if len(servers) == 0 {
		return
	}
	fmt.Fprintf(r.Writer, "  MCP Servers (%d):\n", len(servers))
	for _, s := range servers {
		detail := s.Command
		if detail == "" {
			detail = s.URL
		}
		if detail != "" {
			fmt.Fprintf(r.Writer, "    → %s (%s)\n", s.Name, detail)
		} else {
			fmt.Fprintf(r.Writer, "    → %s\n", s.Name)
		}
	}
}

func (r *CLIReporter) printRules(rules []RuleResult) {
	if len(rules) == 0 {
		return
	}
	fmt.Fprintf(r.Writer, "  Rules (%d):\n", len(rules))
	for _, rule := range rules {
		agent := ""
		if rule.Agent != "" {
			agent = " " + r.st().Dim.Render("("+rule.Agent+")")
		}
		fmt.Fprintf(r.Writer, "    → %s%s%s\n", rule.Name, agent, r.shortHash(rule.Hash))
	}
}

// st returns the styles for the report's writer, created on first use.
func (r *CLIReporter) st() *ui.Styles {
	if r.styles == nil {
		r.styles = ui.NewStyles(r.Writer, r.NoColor)
	}
	return r.styles
}

func (r *CLIReporter) severityIcon(severity string) string {
	st := r.st()
	switch severity {
	case "critical", "high":
		return st.Bad.Render("✗")
	case "medium":
		return st.Warn.Render("!")
	case "low":
		return st.Warn.Render("~")
	default:
		return st.OK.Render("✓")
	}
}

func (r *CLIReporter) severityBadge(severity string) string {
	badge := "[" + strings.ToUpper(severity) + "]"
	st := r.st()
	switch severity {
	case "critical", "high":
		return st.Bad.Render(badge)
	case "medium", "low":
		return st.Warn.Render(badge)
	default:
		return badge
	}
}
