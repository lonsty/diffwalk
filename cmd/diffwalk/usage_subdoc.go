package main

import (
	"strings"
)

// legacySubDoc builds a per-subcommand usageDoc from a group's legacy usage
// text: the usage forms whose command prefix matches (group + " " + sub) go
// into USAGE, and NOTES keeps the prose paragraphs that name the subcommand
// or describe the group as a whole. Every sentence is copied from the group
// help verbatim; nothing is invented, and a short footer points at the group
// overview for the full list.
func legacySubDoc(group, title, raw, sub string, allSubs []string) usageDoc {
	lines := strings.Split(raw, "\n")
	var forms []string
	i := 0
	for i < len(lines) {
		ln := lines[i]
		trim := strings.TrimLeft(ln, " ")
		if ln == "" {
			i++
			break
		}
		if ln == "usage:" {
			i++
			continue
		}
		if strings.HasPrefix(ln, "    ") && len(forms) > 0 {
			forms[len(forms)-1] += " " + strings.TrimSpace(ln)
			i++
			continue
		}
		if strings.HasPrefix(trim, "diffwalk ") {
			forms = append(forms, trim)
			i++
			continue
		}
		break
	}
	prefix := "diffwalk " + group + " " + sub
	var usage []string
	for _, f := range forms {
		if f == prefix || strings.HasPrefix(f, prefix+" ") || strings.HasPrefix(f, prefix+"[") {
			usage = append(usage, f)
		} else if group == "completion" && strings.Contains(f, "<bash|zsh|fish>") {
			usage = append(usage, strings.Replace(f, "<bash|zsh|fish>", sub, 1))
		}
	}
	if len(usage) == 0 {
		usage = forms
	}
	prose := strings.TrimSpace(strings.Join(lines[i:], "\n"))
	if idx := strings.Index(prose, "Every subcommand accepts"); idx >= 0 {
		prose = strings.TrimSpace(prose[:idx])
	}
	var notes []string
	for _, para := range splitUsageParagraphs(prose) {
		if isSharedUsageParagraph(para) {
			notes = append(notes, para)
			continue
		}
		if !usageParagraphMentionsSub(para, sub) {
			continue
		}
		notes = append(notes, usageSentencesForSub(para, sub, allSubs))
	}
	if len(notes) == 0 {
		notes = splitUsageParagraphs(prose)
	}
	notes = append(notes, "Run \"diffwalk "+group+" --help\" for every subcommand's summary and shared options.")
	return usageDoc{
		Title: title,
		Usage: usage,
		Sections: []usageSection{
			{Heading: "NOTES", Lines: notes},
		},
	}
}

// legacySubDocText renders a legacy-derived subcommand document to plain
// wrapped text at the current width.
func legacySubDocText(group, title, raw, sub string) string {
	return usageDocText(legacySubDoc(group, title, raw, sub, nil))
}

// legacySubDocForStream renders and styles a legacy-derived subcommand
// document for stream w.
func legacySubDocForStream(w interface{ Write([]byte) (int, error) }, group, title, raw, sub string) string {
	return usageDocTextFor(w, legacySubDoc(group, title, raw, sub, nil))
}

// splitUsageParagraphs splits prose on blank lines and folds each paragraph's
// line breaks into single spaces.
func splitUsageParagraphs(prose string) []string {
	var out []string
	for _, chunk := range strings.Split(prose, "\n\n") {
		p := strings.Join(strings.Fields(chunk), " ")
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// isSharedUsageParagraph reports whether para is group-wide context that
// applies to every subcommand (storage model, comparison derivation, shared
// config paths).
func isSharedUsageParagraph(para string) bool {
	for _, shared := range []string{
		"The comparison is derived",
		"Review marks (",
		"diffwalk bookmark reads",
		"The global ignore config path",
		"Prints a shell completion script",
		"The zsh script registers",
		"The scripts complete the",
	} {
		if strings.HasPrefix(para, shared) {
			return true
		}
	}
	return false
}

// usageSentencesForSub keeps the sentences of a folded paragraph that are
// about sub: those naming it as a word, and the flag/behaviour sentences that
// follow (a sentence starting with "--" or a shared behavioural clause such
// as "Both are idempotent" or "Paths are resolved"). It keeps the subcommand
// document scoped without dropping the flags described for it.
func usageSentencesForSub(para, sub string, allSubs []string) string {
	var kept []string
	for _, sent := range splitUsageSentences(para) {
		if usageStartsWithOtherSub(sent, sub, allSubs) {
			continue
		}
		if usageParagraphMentionsSub(sent, sub) ||
			(len(kept) > 0 && strings.HasPrefix(sent, "--")) ||
			strings.HasPrefix(sent, "Paths are resolved") ||
			strings.HasPrefix(sent, "Both are idempotent") ||
			strings.HasPrefix(sent, "With no ") ||
			strings.HasPrefix(sent, "Explicitly empty") ||
			strings.HasPrefix(sent, "Without ") {
			kept = append(kept, sent)
		}
	}
	if len(kept) == 0 {
		return para
	}
	return strings.Join(kept, " ")
}

// usageStartsWithOtherSub reports whether a sentence opens with another
// subcommand's name (e.g. "unset removes ..."), so per-subcommand notes do
// not swallow the neighbour's description.
func usageStartsWithOtherSub(sent, sub string, allSubs []string) bool {
	for _, other := range allSubs {
		if other == sub {
			continue
		}
		for _, sep := range []string{" ", "/", ",", ":"} {
			if strings.HasPrefix(sent, other+sep) {
				return true
			}
		}
	}
	return false
}

// usageParagraphMentionsSub reports whether para names sub as a standalone
// word (so "add/remove" matches both add and remove, while "list" does not
// match "lowAttention").
func usageParagraphMentionsSub(para, sub string) bool {
	for i := 0; i+len(sub) <= len(para); i++ {
		if para[i:i+len(sub)] != sub {
			continue
		}
		if i > 0 && isUsageWordChar(para[i-1]) {
			continue
		}
		if i+len(sub) < len(para) && isUsageWordChar(para[i+len(sub)]) {
			continue
		}
		return true
	}
	return false
}

// isUsageWordChar reports whether b continues a word (letter, digit or the
// slash that joins paired subcommands like "add/remove").
func isUsageWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// subUsageSummary returns the summary of name from a COMMANDS summary table.
func subUsageSummary(summaries [][2]string, name string) string {
	for _, kv := range summaries {
		if kv[0] == name {
			return kv[1]
		}
	}
	return name
}

// splitUsageSentences splits a folded paragraph into sentences at ". ",
// keeping the trailing period on each.
func splitUsageSentences(para string) []string {
	var out []string
	start := 0
	for i := 0; i+1 < len(para); i++ {
		if para[i] == '.' && para[i+1] == ' ' {
			if i > 0 && para[i-1] == '.' {
				continue
			}
			out = append(out, strings.TrimSpace(para[start:i+1]))
			start = i + 2
		}
	}
	if tail := strings.TrimSpace(para[start:]); tail != "" {
		out = append(out, tail)
	}
	return out
}

// subNames lists the subcommand names of a COMMANDS summary table.
func subNames(summaries [][2]string) []string {
	out := make([]string, 0, len(summaries))
	for _, kv := range summaries {
		out = append(out, kv[0])
	}
	return out
}
