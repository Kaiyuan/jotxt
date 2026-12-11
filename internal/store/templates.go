package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// templateCatalogVersion is bumped when new default templates should be
// backfilled into databases that were created before the catalog existed.
const templateCatalogVersion = "1"

type seedBlock struct {
	typ     string
	text    string
	checked bool
	props   map[string]any
}

type seedPage struct {
	id, title, icon, cover string
	tags                   []string
	pinned                 bool
	template               bool
	updated                time.Time
	blocks                 []seedBlock
}

// defaultTemplates is the curated starting library. Existing installations get
// any missing entries through seedTemplateCatalog, without touching templates a
// user has already edited.
func defaultTemplates(base time.Time) []seedPage {
	day := func(n int) time.Time { return base.AddDate(0, 0, -n) }
	return []seedPage{
		{
			id: "pg_tpl_meeting", title: "Meeting notes", icon: "🗒", cover: "/assets/covers/cover-dawn.svg",
			tags: []string{"work"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "text", text: "Date · Attendees · Context"},
				{typ: "heading2", text: "Agenda"},
				{typ: "bullet", text: "What needs a decision?"},
				{typ: "bullet", text: "What can wait?"},
				{typ: "heading2", text: "Notes"},
				{typ: "text", text: "Capture the useful bits, not the transcript."},
				{typ: "heading2", text: "Actions"},
				{typ: "todo", text: "Owner · task · due date"},
				{typ: "callout", text: "End with one clear next step and one owner.", props: map[string]any{"icon": "◈", "title": "Leave with a decision"}},
			},
		},
		{
			id: "pg_tpl_reading", title: "Reading log", icon: "📚", cover: "/assets/covers/cover-sand.svg",
			tags: []string{"personal", "learning"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "heading2", text: "Book"},
				{typ: "text", text: "Author · finished on · rating"},
				{typ: "heading3", text: "One idea worth keeping"},
				{typ: "quote", text: "A sentence that changed how you think."},
				{typ: "heading3", text: "Notes in my own words"},
				{typ: "bullet", text: "What surprised me?"},
				{typ: "bullet", text: "What will I try?"},
				{typ: "heading3", text: "Related threads"},
				{typ: "bullet", text: "Books, articles, or people to follow up with"},
			},
		},
		{
			id: "pg_tpl_review", title: "Weekly review", icon: "◇", cover: "/assets/covers/cover-graphite.svg",
			tags: []string{"ritual", "planning"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "heading2", text: "This week"},
				{typ: "todo", text: "What moved forward?"},
				{typ: "todo", text: "What got stuck?"},
				{typ: "heading2", text: "What I learned"},
				{typ: "bullet", text: "A useful lesson"},
				{typ: "bullet", text: "An assumption worth revisiting"},
				{typ: "heading2", text: "Next week"},
				{typ: "todo", text: "Three things that matter"},
				{typ: "callout", text: "Protect the mornings. Batch the shallow work.", props: map[string]any{"icon": "✳", "title": "One rule"}},
			},
		},
		{
			id: "pg_tpl_project", title: "Project brief", icon: "◻", cover: "/assets/covers/cover-sand.svg",
			tags: []string{"work", "planning"}, template: true, updated: day(6),
			blocks: []seedBlock{
				{typ: "heading2", text: "Problem"},
				{typ: "text", text: "One paragraph. Who is hurting, and why now?"},
				{typ: "heading2", text: "Outcome"},
				{typ: "text", text: "What becomes true when this ships?"},
				{typ: "heading2", text: "Scope"},
				{typ: "todo", text: "In scope"},
				{typ: "todo", text: "Out of scope"},
				{typ: "heading2", text: "First move"},
				{typ: "text", text: "The smallest useful step."},
				{typ: "heading2", text: "Risks"},
				{typ: "bullet", text: "What could stop this?"},
			},
		},
		{
			id: "pg_tpl_daily", title: "Daily journal", icon: "📔", cover: "/assets/covers/cover-dawn.svg",
			tags: []string{"personal", "ritual"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "callout", text: "A few quiet minutes before the day starts.", props: map[string]any{"icon": "◈", "title": "Intention"}},
				{typ: "heading2", text: "Morning check-in"},
				{typ: "text", text: "Mood · energy · one word for today"},
				{typ: "todo", text: "Three things that would make today feel good"},
				{typ: "divider"},
				{typ: "heading2", text: "Notes from the day"},
				{typ: "text", text: "What happened? What did I notice?"},
				{typ: "heading3", text: "Gratitude"},
				{typ: "bullet", text: "One person"},
				{typ: "bullet", text: "One small thing"},
				{typ: "bullet", text: "One thing I learned"},
				{typ: "heading3", text: "Tomorrow"},
				{typ: "todo", text: "First small step"},
				{typ: "quote", text: "Keep it short enough to return to."},
			},
		},
		{
			id: "pg_tpl_weekly_plan", title: "Weekly plan", icon: "🗓", cover: "/assets/covers/cover-graphite.svg",
			tags: []string{"planning", "work"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "callout", text: "Choose the week before the week chooses you.", props: map[string]any{"icon": "◈", "title": "Weekly intention"}},
				{typ: "heading2", text: "Priorities"},
				{typ: "numbered", text: "The one thing"},
				{typ: "numbered", text: "Two supporting outcomes"},
				{typ: "numbered", text: "Everything else"},
				{typ: "heading2", text: "Calendar"},
				{typ: "text", text: "Key meetings · deep-work blocks · buffers"},
				{typ: "heading2", text: "Open loops"},
				{typ: "todo", text: "What needs a reply?"},
				{typ: "todo", text: "What needs a decision?"},
				{typ: "callout", text: "If it doesn’t fit, it isn’t a priority.", props: map[string]any{"icon": "✳", "title": "Rule"}},
			},
		},
		{
			id: "pg_tpl_monthly", title: "Monthly review", icon: "📈", cover: "/assets/covers/cover-ocean.svg",
			tags: []string{"ritual", "planning"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Month · one word for the season"},
				{typ: "heading2", text: "What happened"},
				{typ: "text", text: "The short version, in a few lines."},
				{typ: "heading2", text: "Wins"},
				{typ: "bullet", text: "What moved forward?"},
				{typ: "bullet", text: "What surprised me?"},
				{typ: "heading2", text: "Lessons"},
				{typ: "quote", text: "What would I do differently next month?"},
				{typ: "heading2", text: "Metrics"},
				{typ: "text", text: "Health · work · money · relationships · energy"},
				{typ: "heading2", text: "Next month"},
				{typ: "todo", text: "One direction"},
				{typ: "todo", text: "One habit to protect"},
				{typ: "callout", text: "A month is long enough to notice a pattern and short enough to change it.", props: map[string]any{"icon": "◈", "title": "Look for the pattern"}},
			},
		},
		{
			id: "pg_tpl_article", title: "Article notes", icon: "🗞", cover: "/assets/covers/cover-sand.svg",
			tags: []string{"reading", "learning"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Source · author · published · link"},
				{typ: "heading2", text: "Thesis"},
				{typ: "quote", text: "The argument in one or two sentences."},
				{typ: "heading2", text: "Key points"},
				{typ: "bullet", text: "First idea"},
				{typ: "bullet", text: "Second idea"},
				{typ: "bullet", text: "What the author assumes"},
				{typ: "heading2", text: "My take"},
				{typ: "text", text: "What I agree with, what I doubt, and what connects to other notes."},
				{typ: "heading2", text: "Actions"},
				{typ: "todo", text: "One thing to try or read next"},
			},
		},
		{
			id: "pg_tpl_lecture", title: "Lecture notes", icon: "🎓", cover: "/assets/covers/cover-forest.svg",
			tags: []string{"learning"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Course · lecturer · date"},
				{typ: "heading2", text: "Big idea"},
				{typ: "text", text: "The one idea the lecture was built around."},
				{typ: "heading2", text: "Key concepts"},
				{typ: "bullet", text: "Concept · definition · example"},
				{typ: "heading2", text: "Questions"},
				{typ: "todo", text: "What is still unclear?"},
				{typ: "heading2", text: "Summary in my own words"},
				{typ: "text", text: "Close the slides and explain it simply."},
				{typ: "callout", text: "Review within 24 hours, then again in a week.", props: map[string]any{"icon": "⚡", "title": "Spaced review"}},
			},
		},
		{
			id: "pg_tpl_one_on_one", title: "1:1 notes", icon: "👥", cover: "/assets/covers/cover-clay.svg",
			tags: []string{"work", "people"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Person · date · context"},
				{typ: "heading2", text: "Wins"},
				{typ: "bullet", text: "What went well since we last spoke?"},
				{typ: "heading2", text: "Challenges"},
				{typ: "bullet", text: "What feels heavy or unclear?"},
				{typ: "heading2", text: "Growth & feedback"},
				{typ: "text", text: "What are they practicing? What support would help?"},
				{typ: "heading2", text: "Actions"},
				{typ: "todo", text: "Owner · task · follow-up date"},
				{typ: "callout", text: "Listen more than you talk.", props: map[string]any{"icon": "◈", "title": "Reminder"}},
			},
		},
		{
			id: "pg_tpl_decision", title: "Decision log", icon: "⚖️", cover: "/assets/covers/cover-graphite.svg",
			tags: []string{"work", "thinking"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Decision · date · owner"},
				{typ: "heading2", text: "Context"},
				{typ: "text", text: "Why does this decision need to be made now?"},
				{typ: "heading2", text: "Options"},
				{typ: "numbered", text: "Option A"},
				{typ: "numbered", text: "Option B"},
				{typ: "heading2", text: "Criteria"},
				{typ: "bullet", text: "Cost · speed · risk · reversibility"},
				{typ: "heading2", text: "Decision"},
				{typ: "callout", text: "We chose … because …", props: map[string]any{"icon": "✳", "title": "Choice"}},
				{typ: "heading2", text: "Review"},
				{typ: "todo", text: "Revisit on …"},
				{typ: "text", text: "What would change our mind?"},
			},
		},
		{
			id: "pg_tpl_brainstorm", title: "Brainstorm", icon: "🧠", cover: "/assets/covers/cover-dawn.svg",
			tags: []string{"ideas"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Prompt · constraints · timebox"},
				{typ: "heading2", text: "Wild ideas"},
				{typ: "bullet", text: "No filtering yet — write the obvious and the strange."},
				{typ: "heading2", text: "Clusters"},
				{typ: "text", text: "Group the ideas that belong together and name each group."},
				{typ: "heading2", text: "One next bet"},
				{typ: "todo", text: "Smallest experiment"},
				{typ: "quote", text: "Quantity first, quality later."},
			},
		},
		{
			id: "pg_tpl_trip", title: "Trip planner", icon: "🧭", cover: "/assets/covers/cover-ocean.svg",
			tags: []string{"travel", "planning"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Destination · dates · travelers"},
				{typ: "heading2", text: "Itinerary"},
				{typ: "todo", text: "Day 1 · arrive · check in"},
				{typ: "todo", text: "Day 2 · main experience"},
				{typ: "heading2", text: "Bookings"},
				{typ: "todo", text: "Transport"},
				{typ: "todo", text: "Stay"},
				{typ: "todo", text: "Tickets & reservations"},
				{typ: "heading2", text: "Packing"},
				{typ: "bullet", text: "Documents · chargers · layers"},
				{typ: "heading2", text: "Budget"},
				{typ: "text", text: "Transport · stay · food · activities · buffer"},
				{typ: "callout", text: "Leave one afternoon unscheduled.", props: map[string]any{"icon": "◈", "title": "Travel rule"}},
			},
		},
		{
			id: "pg_tpl_habit", title: "Habit tracker", icon: "🌱", cover: "/assets/covers/cover-forest.svg",
			tags: []string{"health", "personal"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Habit · start date · why it matters"},
				{typ: "heading2", text: "Cue → routine → reward"},
				{typ: "bullet", text: "Cue:"},
				{typ: "bullet", text: "Routine:"},
				{typ: "bullet", text: "Reward:"},
				{typ: "heading2", text: "This week"},
				{typ: "todo", text: "Monday"},
				{typ: "todo", text: "Tuesday"},
				{typ: "todo", text: "Wednesday"},
				{typ: "todo", text: "Thursday"},
				{typ: "todo", text: "Friday"},
				{typ: "todo", text: "Saturday"},
				{typ: "todo", text: "Sunday"},
				{typ: "heading2", text: "Reflection"},
				{typ: "text", text: "What made it easier? What got in the way?"},
				{typ: "callout", text: "Never miss twice.", props: map[string]any{"icon": "✳", "title": "Rule"}},
			},
		},
		{
			id: "pg_tpl_research", title: "Research brief", icon: "🔬", cover: "/assets/covers/cover-sand.svg",
			tags: []string{"learning", "work"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Question · owner · deadline"},
				{typ: "heading2", text: "Why this question"},
				{typ: "text", text: "What decision or understanding depends on the answer?"},
				{typ: "heading2", text: "What we know"},
				{typ: "bullet", text: "Existing evidence and assumptions"},
				{typ: "heading2", text: "Sources"},
				{typ: "bullet", text: "Source · link · notes"},
				{typ: "heading2", text: "Findings"},
				{typ: "text", text: "What the evidence actually says."},
				{typ: "heading2", text: "Open questions"},
				{typ: "todo", text: "What still needs an answer?"},
				{typ: "callout", text: "Write the answer first, then test it.", props: map[string]any{"icon": "◈", "title": "Method"}},
			},
		},
		{
			id: "pg_tpl_incident", title: "Incident postmortem", icon: "🛠", cover: "/assets/covers/cover-graphite.svg",
			tags: []string{"engineering", "work"}, template: true, updated: day(5),
			blocks: []seedBlock{
				{typ: "text", text: "Severity · status · owner · date"},
				{typ: "heading2", text: "Summary"},
				{typ: "text", text: "What happened, in plain language?"},
				{typ: "heading2", text: "Impact"},
				{typ: "text", text: "Who was affected, and for how long?"},
				{typ: "heading2", text: "Timeline"},
				{typ: "bullet", text: "HH:MM · event"},
				{typ: "heading2", text: "Root cause"},
				{typ: "text", text: "The system condition that made this possible."},
				{typ: "heading2", text: "What went well"},
				{typ: "bullet", text: "Detection, response, communication"},
				{typ: "heading2", text: "Action items"},
				{typ: "todo", text: "Owner · action · due date"},
				{typ: "callout", text: "Blameless. Focus on systems, not people.", props: map[string]any{"icon": "✳", "title": "Ground rule"}},
			},
		},
	}
}

func insertSeedPage(tx *sql.Tx, p seedPage, position int) error {
	tags, _ := json.Marshal(p.tags)
	created := p.updated.Add(-72 * time.Hour)
	if _, err := tx.Exec(`INSERT INTO pages (id,owner_id,title,icon,cover,tags,parent_id,position,pinned,is_template,is_public,public_slug,created_at,updated_at,trashed_at)
		VALUES (?,NULL,?,?,?,?,NULL,?,?,?,0,NULL,?,?,NULL)`,
		p.id, p.title, p.icon, p.cover, string(tags), float64(position), boolInt(p.pinned), boolInt(p.template),
		created.Format(time.RFC3339Nano), p.updated.Format(time.RFC3339Nano)); err != nil {
		return err
	}
	for j, b := range p.blocks {
		props := b.props
		if props == nil {
			props = map[string]any{}
		}
		propsJSON, _ := json.Marshal(props)
		if _, err := tx.Exec(`INSERT INTO blocks (id,page_id,type,text,checked,props,position,created_at,updated_at)
			VALUES (?,?,?,?,?,?,?,?,?)`,
			fmt.Sprintf("blk_seed_%s_%02d", p.id, j), p.id, b.typ, b.text, boolInt(b.checked), string(propsJSON),
			float64(j), created.Format(time.RFC3339Nano), p.updated.Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	return nil
}

// seedTemplateCatalog adds newly introduced default templates to existing
// databases once per catalog version. Existing pages, including templates the
// user has edited, are never overwritten.
func (s *Store) seedTemplateCatalog() error {
	if s.GetSetting("template_catalog_version") == templateCatalogVersion {
		return nil
	}
	templates := defaultTemplates(time.Now().UTC())
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, p := range templates {
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM pages WHERE id=?`, p.id).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		if err := insertSeedPage(tx, p, 100+i); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO settings (key,value) VALUES ('template_catalog_version',?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, templateCatalogVersion); err != nil {
		return err
	}
	return tx.Commit()
}
