package main

import (
	"io"
	"strings"
)

// usageDoc is the structured form of one command's help: a title line
// ("diffwalk comment list — ..."), a USAGE block (one command form per
// line), and titled sections whose lines are either prose paragraphs or
// definition rows ("--flag VALUE   description"). render writes the plain
// text that formatUsage then wraps to the output width, so every command's
// help shares the same headings and alignment as the top-level help.
type usageDoc struct {
	Title    string
	Usage    []string
	Sections []usageSection
}

// usageSection is one titled block of a usageDoc.
type usageSection struct {
	Heading string
	Lines   []string
}

// usageDocRender writes the document: the title line, a blank line, USAGE
// with the command forms indented two spaces, then each section headed by
// its upper-case heading and followed by its lines. Sections are separated by
// one blank line; trailing blank lines are dropped.
func (d usageDoc) render() string {
	var b strings.Builder
	if d.Title != "" {
		b.WriteString(d.Title)
		b.WriteString("\n\n")
	}
	b.WriteString("USAGE\n")
	for _, u := range d.Usage {
		b.WriteString("  ")
		b.WriteString(u)
		b.WriteString("\n")
	}
	for _, sec := range d.Sections {
		b.WriteString("\n")
		b.WriteString(sec.Heading)
		b.WriteString("\n")
		for _, ln := range sec.Lines {
			if ln == "" {
				b.WriteString("\n")
				continue
			}
			if strings.HasPrefix(ln, " ") {
				b.WriteString(ln)
			} else {
				b.WriteString("  ")
				b.WriteString(ln)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// usageDocText renders a usageDoc wrapped to the COLUMNS width, the same
// pipeline every --help output uses.
func usageDocText(d usageDoc) string { return usageText(d.render()) }

// usageDocTextFor renders and styles a usageDoc for stream w.
func usageDocTextFor(w io.Writer, d usageDoc) string { return usageTextFor(w, d.render()) }

// usageDef formats one definition row: the key column padded to column 24
// with a two-space gap before the description, so the formatter aligns
// continuation rows to the description column.
func usageDef(key, desc string) string {
	if len(key) < 22 {
		return key + strings.Repeat(" ", 24-len(key)) + desc
	}
	// Long keys still get a clear two-space gap; the formatter's definition
	// detection treats the first 2+ space run as the description column.
	return key + "  " + desc
}

// usageCommand formats one COMMANDS table row: the subcommand name padded to
// width columns followed by its one-line summary.
func usageCommand(name, summary string) string {
	if len(name) < 14 {
		return name + strings.Repeat(" ", 16-len(name)) + summary
	}
	return name + "  " + summary
}

// usageNotes joins prose paragraphs into section lines with blank lines
// between them (each paragraph keeps its own wrapping; formatUsage re-wraps).
func usageNotes(paras ...string) []string {
	var out []string
	for i, p := range paras {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, strings.Split(strings.TrimRight(p, "\n"), "\n")...)
	}
	return out
}

// usageDocFromLegacy converts a legacy usage constant (a leading "usage:"
// block of synopsis lines followed by prose) into a structured usageDoc: the
// synopsis lines become the USAGE block, the remaining paragraphs go under
// NOTES, and an optional COMMANDS table is inserted before NOTES.
func usageDocFromLegacy(title, raw string, commands []string) usageDoc {
	lines := strings.Split(raw, "\n")
	var usage []string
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
		if strings.HasPrefix(ln, "    ") && len(usage) > 0 {
			// Continuation of an existing synopsis form.
			usage[len(usage)-1] += " " + strings.TrimSpace(ln)
			i++
			continue
		}
		if strings.HasPrefix(trim, "diffwalk ") {
			usage = append(usage, trim)
			i++
			continue
		}
		break
	}
	// Strip the legacy closing sentence ("Every subcommand accepts -h/--help
	// and prints this usage on stdout (exit 0)."): the structured USAGE already
	// states it, and for comment groups each subcommand has its own document.
	prose := strings.TrimSpace(strings.Join(lines[i:], "\n"))
	if idx := strings.Index(prose, "Every subcommand accepts"); idx >= 0 {
		prose = strings.TrimSpace(prose[:idx])
	}
	doc := usageDoc{Title: title, Usage: usage}
	if len(commands) > 0 {
		doc.Sections = append(doc.Sections, usageSection{Heading: "COMMANDS", Lines: commands})
	}
	if prose != "" {
		doc.Sections = append(doc.Sections, usageSection{Heading: "NOTES", Lines: strings.Split(prose, "\n")})
	}
	return doc
}

// legacyGroupDoc builds the structured group help for the command families
// whose full reference is still the legacy prose: USAGE from the synopsis
// lines, COMMANDS when given, then the original notes wrapped to width.
func legacyGroupDoc(title, raw string, summaries [][2]string) string {
	commands := make([]string, 0, len(summaries))
	for _, kv := range summaries {
		commands = append(commands, usageCommand(kv[0], kv[1]))
	}
	return usageDocText(usageDocFromLegacy(title, raw, commands))
}
