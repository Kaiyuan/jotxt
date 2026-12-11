import { t } from "./i18n.js";

// Stable template ids keep the display copy localizable without rewriting the
// stored seed titles. Unknown templates fall back to their stored title/preview.
const META = {
  pg_tpl_meeting: ["template.meeting", "template.meetingDesc"],
  pg_tpl_reading: ["template.reading", "template.readingDesc"],
  pg_tpl_review: ["template.review", "template.reviewDesc"],
  pg_tpl_project: ["template.project", "template.projectDesc"],
  pg_tpl_daily: ["template.daily", "template.dailyDesc"],
  pg_tpl_weekly_plan: ["template.weeklyPlan", "template.weeklyPlanDesc"],
  pg_tpl_monthly: ["template.monthly", "template.monthlyDesc"],
  pg_tpl_article: ["template.article", "template.articleDesc"],
  pg_tpl_lecture: ["template.lecture", "template.lectureDesc"],
  pg_tpl_one_on_one: ["template.oneOnOne", "template.oneOnOneDesc"],
  pg_tpl_decision: ["template.decision", "template.decisionDesc"],
  pg_tpl_brainstorm: ["template.brainstorm", "template.brainstormDesc"],
  pg_tpl_trip: ["template.trip", "template.tripDesc"],
  pg_tpl_habit: ["template.habit", "template.habitDesc"],
  pg_tpl_research: ["template.research", "template.researchDesc"],
  pg_tpl_incident: ["template.incident", "template.incidentDesc"],
};

export function templateMeta(template) {
  const keys = template && META[template.id];
  return {
    title: keys ? t(keys[0]) : template?.title || t("common.untitled"),
    description: keys ? t(keys[1]) : template?.preview || t("templates.fallback"),
  };
}

export function templateTitle(template) {
  return templateMeta(template).title;
}

export function templateDescription(template) {
  return templateMeta(template).description;
}
