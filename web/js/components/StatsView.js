import { computed, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { navigate, pagePath } from "../lib/router.js";
import { api } from "../lib/api.js";
import { t, formatNumber, currentIntl } from "../lib/i18n.js";
import { formatLongDate, formatTime, formatShortDate, plural } from "../lib/format.js";

const DAY_MS = 24 * 60 * 60 * 1000;
const HEAT_WEEKS = 16;

function startOfDay(value = new Date()) {
  const date = new Date(value);
  date.setHours(0, 0, 0, 0);
  return date;
}

function addDays(value, count) {
  const date = new Date(value);
  date.setDate(date.getDate() + count);
  return date;
}

function startOfMonth(value) {
  const date = startOfDay(value);
  date.setDate(1);
  return date;
}

function addMonths(value, count) {
  const date = startOfMonth(value);
  date.setMonth(date.getMonth() + count);
  return date;
}

function dayKey(value) {
  const date = new Date(value);
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${date.getFullYear()}-${month}-${day}`;
}

function sameDay(a, b) {
  return dayKey(a) === dayKey(b);
}

function intlDate(options, value) {
  try {
    return new Intl.DateTimeFormat(currentIntl(), options).format(value);
  } catch (err) {
    return new Date(value).toDateString();
  }
}

function sparkPath(values) {
  if (!values.length) return "";
  const max = Math.max(...values, 1);
  return values
    .map((value, index) => {
      const x = values.length === 1 ? 0 : (index / (values.length - 1)) * 84;
      const y = 22 - (Math.max(0, value) / max) * 18;
      return `${index === 0 ? "M" : "L"}${x.toFixed(1)} ${y.toFixed(1)}`;
    })
    .join(" ");
}

export default {
  name: "StatsView",
  components: { AppIcon },
  setup() {
    const stats = ref(null);
    const loading = ref(true);
    const error = ref("");
    const range = ref(7);
    const today = ref(startOfDay());
    const monthCursor = ref(startOfMonth(today.value));
    const selectedDay = ref(today.value);

    async function load() {
      loading.value = true;
      error.value = "";
      try {
        stats.value = await api.stats();
      } catch (err) {
        error.value = t("stats.error");
      } finally {
        loading.value = false;
      }
    }

    onMounted(load);

    const pages = computed(() =>
      (stats.value?.pages || []).map((page) => ({
        ...page,
        created: new Date(page.createdAt),
        updated: new Date(page.updatedAt),
      }))
    );
    const totals = computed(() => stats.value?.totals || {});

    const dayMap = computed(() => {
      const map = new Map();
      for (const page of pages.value) {
        const key = dayKey(page.updated);
        const bucket = map.get(key) || { words: 0, blocks: 0, pages: 0 };
        bucket.words += page.words || 0;
        bucket.blocks += page.blocks || 0;
        bucket.pages += 1;
        map.set(key, bucket);
      }
      return map;
    });

    const streaks = computed(() => {
      const keys = [...dayMap.value.keys()].sort();
      let best = 0;
      let run = 0;
      let previous = null;
      for (const key of keys) {
        const current = new Date(`${key}T00:00:00`);
        run = previous && current - previous === DAY_MS ? run + 1 : 1;
        if (run > best) best = run;
        previous = current;
      }
      let cursor = today.value;
      if (!dayMap.value.has(dayKey(cursor))) cursor = addDays(cursor, -1);
      let currentStreak = 0;
      while (dayMap.value.has(dayKey(cursor))) {
        currentStreak += 1;
        cursor = addDays(cursor, -1);
      }
      return { current: currentStreak, best };
    });

    const rangeDays = computed(() => {
      const list = [];
      for (let i = 13; i >= 0; i -= 1) list.push(addDays(today.value, -i));
      return list;
    });

    const weekly = computed(() => {
      const start = addDays(today.value, -6);
      const touched = pages.value.filter((page) => page.updated >= start);
      const created = pages.value.filter((page) => page.created >= start);
      return {
        words: touched.reduce((sum, page) => sum + (page.words || 0), 0),
        blocks: touched.reduce((sum, page) => sum + (page.blocks || 0), 0),
        pages: created.length,
      };
    });

    const metrics = computed(() => {
      const wordSpark = rangeDays.value.map((day) => dayMap.value.get(dayKey(day))?.words || 0);
      const blockSpark = rangeDays.value.map((day) => dayMap.value.get(dayKey(day))?.blocks || 0);
      const pagesSpark = rangeDays.value.map(
        (day) => pages.value.filter((page) => sameDay(page.created, day)).length
      );
      const activeSpark = rangeDays.value.map((day) => (dayMap.value.has(dayKey(day)) ? 1 : 0));
      return [
        {
          key: "pages",
          label: t("stats.pages"),
          icon: "files",
          value: formatNumber(totals.value.pages || 0),
          delta: t("stats.pagesThisWeek", { n: formatNumber(weekly.value.pages) }),
          up: weekly.value.pages > 0,
          spark: sparkPath(pagesSpark),
        },
        {
          key: "words",
          label: t("stats.words"),
          icon: "align-left",
          value: formatNumber(totals.value.words || 0),
          delta: t("stats.wordsThisWeek", { n: formatNumber(weekly.value.words) }),
          up: weekly.value.words > 0,
          spark: sparkPath(wordSpark),
        },
        {
          key: "streak",
          label: t("stats.dayStreak"),
          icon: "trending-up",
          value: formatNumber(streaks.value.current),
          delta: t("stats.bestStreak", { n: formatNumber(streaks.value.best) }),
          up: false,
          spark: sparkPath(activeSpark),
        },
        {
          key: "blocks",
          label: t("stats.blocks"),
          icon: "layout-template",
          value: formatNumber(totals.value.blocks || 0),
          delta: t("stats.blocksThisWeek", { n: formatNumber(weekly.value.blocks) }),
          up: weekly.value.blocks > 0,
          spark: sparkPath(blockSpark),
        },
      ];
    });

    const bars = computed(() => {
      const count = range.value;
      const days = [];
      for (let i = count - 1; i >= 0; i -= 1) {
        const date = addDays(today.value, -i);
        const bucket = dayMap.value.get(dayKey(date));
        days.push({ date, words: bucket?.words || 0 });
      }
      const max = Math.max(...days.map((day) => day.words), 1);
      return days.map((day, index) => ({
        ...day,
        height: day.words ? Math.max(4, Math.round((day.words / max) * 100)) : 0,
        peak: day.words > 0 && day.words === max,
        showValue: count <= 7 && day.words > 0,
        showLabel: count <= 7 || index % 5 === 0 || index === days.length - 1,
        label: count <= 7 ? intlDate({ weekday: "short" }, day.date) : intlDate({ day: "numeric" }, day.date),
        title: t("stats.barTitle", { date: formatLongDate(day.date), n: formatNumber(day.words) }),
      }));
    });

    const rangeWords = computed(() => bars.value.reduce((sum, day) => sum + day.words, 0));

    const tagData = computed(() => {
      const counts = new Map();
      for (const page of pages.value) {
        for (const tag of page.tags || []) {
          const name = String(tag || "").trim();
          if (!name) continue;
          counts.set(name, (counts.get(name) || 0) + 1);
        }
      }
      const sorted = [...counts.entries()]
        .map(([name, count]) => ({ name, count }))
        .sort((a, b) => b.count - a.count || a.name.localeCompare(b.name));
      const items = sorted.slice(0, 4);
      const rest = sorted.slice(4);
      if (rest.length) {
        items.push({
          name: t("stats.other"),
          count: rest.reduce((sum, item) => sum + item.count, 0),
        });
      }
      const total = items.reduce((sum, item) => sum + item.count, 0);
      let cursor = 0;
      const segments = items.map((item, index) => {
        const start = cursor;
        cursor += item.count;
        const color = `var(--chart-${Math.min(index + 1, 4)})`;
        item.color = color;
        return { color, start: (start / total) * 100, end: (cursor / total) * 100 };
      });
      return {
        items,
        total,
        gradient: segments.map((segment) => `${segment.color} ${segment.start}% ${segment.end}%`).join(", "),
        tagged: pages.value.filter((page) => (page.tags || []).length).length,
      };
    });

    const weekdays = computed(() => {
      const base = new Date(2024, 0, 1); // Monday
      return Array.from({ length: 7 }, (_, index) =>
        intlDate({ weekday: "short" }, addDays(base, index))
      );
    });

    const monthCells = computed(() => {
      const first = startOfMonth(monthCursor.value);
      const offset = (first.getDay() + 6) % 7;
      const start = addDays(first, -offset);
      return Array.from({ length: 42 }, (_, index) => {
        const date = addDays(start, index);
        const bucket = dayMap.value.get(dayKey(date));
        const count = bucket?.pages || 0;
        return {
          date,
          key: dayKey(date),
          count,
          inMonth: date.getMonth() === monthCursor.value.getMonth(),
          isToday: sameDay(date, today.value),
          selected: sameDay(date, selectedDay.value),
          dots: Array.from({ length: Math.min(count, 3) }, () => true),
          aria: count ? t("stats.dayAria", { date: formatLongDate(date), n: plural(count, "note") }) : formatLongDate(date),
        };
      });
    });

    const monthTitle = computed(() => intlDate({ month: "long", year: "numeric" }, monthCursor.value));

    const monthSummary = computed(() => {
      const month = monthCursor.value.getMonth();
      const year = monthCursor.value.getFullYear();
      const touched = pages.value.filter(
        (page) => page.updated.getMonth() === month && page.updated.getFullYear() === year
      );
      return {
        notes: touched.length,
        words: touched.reduce((sum, page) => sum + (page.words || 0), 0),
      };
    });

    const agenda = computed(() => {
      const items = pages.value
        .filter((page) => sameDay(page.updated, selectedDay.value))
        .sort((a, b) => b.updated - a.updated);
      return {
        items,
        notes: items.length,
        words: items.reduce((sum, page) => sum + (page.words || 0), 0),
      };
    });

    const selectedLabel = computed(() => formatLongDate(selectedDay.value));

    function selectDay(cell) {
      selectedDay.value = startOfDay(cell.date);
      if (!cell.inMonth) monthCursor.value = startOfMonth(cell.date);
    }

    function shiftMonth(count) {
      monthCursor.value = addMonths(monthCursor.value, count);
      selectedDay.value = startOfDay(monthCursor.value);
    }

    function goToday() {
      today.value = startOfDay();
      monthCursor.value = startOfMonth(today.value);
      selectedDay.value = today.value;
    }

    const heatmap = computed(() => {
      const weekStart = addDays(today.value, -((today.value.getDay() + 6) % 7));
      const start = addDays(weekStart, -(HEAT_WEEKS - 1) * 7);
      const cells = [];
      for (let index = 0; index < HEAT_WEEKS * 7; index += 1) {
        const date = addDays(start, index);
        const bucket = dayMap.value.get(dayKey(date));
        cells.push({
          date,
          key: dayKey(date),
          words: bucket?.words || 0,
          notes: bucket?.pages || 0,
          future: date > today.value,
        });
      }
      const max = Math.max(...cells.map((cell) => cell.words), 1);
      for (const cell of cells) {
        cell.level = cell.words
          ? max <= 1
            ? 2
            : Math.min(4, Math.ceil((cell.words / max) * 4))
          : 0;
        cell.aria = t("stats.cellTitle", { date: formatLongDate(cell.date), n: formatNumber(cell.words) });
      }
      return {
        cells,
        activeDays: cells.filter((cell) => cell.words > 0).length,
        words: cells.reduce((sum, cell) => sum + cell.words, 0),
      };
    });

    function openPage(id) {
      navigate(pagePath(id));
    }

    return {
      stats,
      loading,
      error,
      range,
      pages,
      totals,
      metrics,
      bars,
      rangeWords,
      tagData,
      weekdays,
      monthCells,
      monthTitle,
      monthSummary,
      agenda,
      selectedLabel,
      heatmap,
      streaks,
      selectDay,
      shiftMonth,
      goToday,
      openPage,
      formatNumber,
      formatTime,
      formatShortDate,
      plural,
      load,
      t,
    };
  },
  template: `
<div class="view stats-view">
  <div class="stats-view__inner">
    <div class="folder-view__eyebrow"><AppIcon name="bar-chart" :size="12" /> {{ t('stats.eyebrow') }}</div>
    <div class="stats-view__title-row">
      <div>
        <h1>{{ t('stats.title') }}</h1>
        <p class="stats-view__desc">{{ t('stats.desc') }}</p>
      </div>
      <button class="btn btn--sm" type="button" :disabled="loading" @click="load">
        <AppIcon name="refresh" :size="12" /> {{ t('stats.refresh') }}
      </button>
    </div>

    <div v-if="loading" class="stats-loading">{{ t('stats.loading') }}</div>
    <div v-else-if="error" class="stats-empty">
      <p>{{ error }}</p>
      <button class="btn btn--sm" type="button" @click="load">{{ t('stats.retry') }}</button>
    </div>

    <template v-else>
      <div class="stats-label">{{ t('stats.atAGlance') }}</div>
      <div class="metric-grid">
        <div v-for="metric in metrics" :key="metric.key" class="metric">
          <div class="metric__label">
            <AppIcon :name="metric.icon" :size="13" />
            {{ metric.label }}
          </div>
          <div class="metric__value">{{ metric.value }}</div>
          <div class="metric__delta" :class="{ 'metric__delta--up': metric.up }">{{ metric.delta }}</div>
          <svg class="metric__spark" viewBox="0 0 84 24" preserveAspectRatio="none" aria-hidden="true">
            <path :d="metric.spark" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
          </svg>
        </div>
      </div>

      <div class="stats-pair">
        <div class="chart-card">
          <div class="chart-card__head">
            <div>
              <div class="chart-card__title">{{ t('stats.wordsChart') }}</div>
              <div class="chart-card__sub">{{ t('stats.wordsChartSub', { n: formatNumber(rangeWords), days: range }) }}</div>
            </div>
            <div class="chart-card__actions">
              <div class="segmented" :aria-label="t('stats.rangeAria')">
                <button type="button" :class="{ 'is-active': range === 7 }" @click="range = 7">7d</button>
                <button type="button" :class="{ 'is-active': range === 30 }" @click="range = 30">30d</button>
              </div>
            </div>
          </div>
          <div class="bar-chart">
            <div
              v-for="bar in bars"
              :key="bar.words + ':' + bar.date"
              class="bar-chart__col"
              :class="{ 'is-peak': bar.peak }"
              :title="bar.title"
            >
              <span v-if="bar.showValue" class="bar-chart__value">{{ formatNumber(bar.words) }}</span>
              <span class="bar-chart__bar" :style="{ '--h': bar.height + '%' }"></span>
              <span class="bar-chart__label">{{ bar.showLabel ? bar.label : '' }}</span>
            </div>
          </div>
        </div>

        <div class="chart-card">
          <div class="chart-card__head">
            <div>
              <div class="chart-card__title">{{ t('stats.pagesByTag') }}</div>
              <div class="chart-card__sub">{{ t('stats.pagesByTagSub', { n: formatNumber(tagData.tagged), total: formatNumber(totals.pages || 0) }) }}</div>
            </div>
            <span class="chip">{{ t('stats.allTime') }}</span>
          </div>
          <div v-if="tagData.items.length" class="donut-chart">
            <div
              class="donut-chart__ring"
              :style="{ background: 'conic-gradient(' + tagData.gradient + ')' }"
              role="img"
              :aria-label="t('stats.tagsAria', { n: formatNumber(tagData.total) })"
            >
              <span class="donut-chart__center">
                <span class="donut-chart__value">{{ formatNumber(totals.pages || 0) }}</span>
                <span class="donut-chart__name">{{ t('stats.pagesUnit') }}</span>
              </span>
            </div>
            <div class="chart-legend">
              <div v-for="item in tagData.items" :key="item.name" class="chart-legend__item">
                <span class="chart-legend__swatch" :style="{ '--c': item.color }"></span>
                <span class="chart-legend__label">{{ item.name }}</span>
                <span class="chart-legend__value">{{ formatNumber(item.count) }}</span>
              </div>
            </div>
          </div>
          <p v-else class="stats-empty-inline">{{ t('stats.noTags') }}</p>
        </div>
      </div>

      <div class="calendar-layout stats-calendar">
        <div class="calendar">
          <div class="calendar__head">
            <div>
              <div class="calendar__title">{{ monthTitle }}</div>
              <div class="calendar__sub">{{ t('stats.monthSub', { n: plural(monthSummary.notes, 'note'), words: formatNumber(monthSummary.words) }) }}</div>
            </div>
            <div class="calendar__nav">
              <button class="icon-btn" type="button" :title="t('stats.prevMonth')" @click="shiftMonth(-1)">
                <AppIcon name="chevron-left" :size="14" />
              </button>
              <button class="chip" type="button" @click="goToday">{{ t('common.today') }}</button>
              <button class="icon-btn" type="button" :title="t('stats.nextMonth')" @click="shiftMonth(1)">
                <AppIcon name="chevron-right" :size="14" />
              </button>
            </div>
          </div>
          <div class="calendar__weekdays" aria-hidden="true">
            <span v-for="day in weekdays" :key="day" class="calendar__weekday">{{ day }}</span>
          </div>
          <div class="calendar__grid">
            <button
              v-for="cell in monthCells"
              :key="cell.key"
              class="calendar__day"
              :class="{ 'calendar__day--muted': !cell.inMonth, 'calendar__day--today': cell.isToday, 'calendar__day--selected': cell.selected }"
              type="button"
              :aria-label="cell.aria"
              :aria-pressed="cell.selected ? 'true' : 'false'"
              @click="selectDay(cell)"
            >
              <span>{{ cell.date.getDate() }}</span>
              <span class="calendar__dots">
                <span v-for="(dot, index) in cell.dots" :key="index" class="calendar__dot"></span>
              </span>
            </button>
          </div>
        </div>

        <aside class="agenda" :aria-label="selectedLabel">
          <div class="agenda__head">
            <div>
              <div class="agenda__date">{{ selectedLabel }}</div>
              <div class="agenda__meta">{{ t('stats.agendaMeta', { n: plural(agenda.notes, 'note'), words: formatNumber(agenda.words) }) }}</div>
            </div>
          </div>
          <button
            v-for="page in agenda.items"
            :key="page.id"
            class="agenda__item agenda__item--button"
            type="button"
            @click="openPage(page.id)"
          >
            <span class="agenda__time">{{ formatTime(page.updated) }}</span>
            <span class="agenda__body">
              <span class="agenda__title">{{ page.title || t('common.untitled') }}</span>
              <span class="agenda__item-meta">{{ (page.tags || []).join(' · ') || t('common.noTags') }} · {{ t('stats.wordCount', { n: formatNumber(page.words) }) }}</span>
            </span>
          </button>
          <p v-if="!agenda.items.length" class="stats-empty-inline">{{ t('stats.noNotesDay') }}</p>
        </aside>
      </div>

      <div class="chart-card stats-activity">
        <div class="chart-card__head">
          <div>
            <div class="chart-card__title">{{ t('stats.activity') }}</div>
            <div class="chart-card__sub">{{ t('stats.activitySub') }}</div>
          </div>
          <div class="heatmap__legend" aria-hidden="true">
            <span>{{ t('stats.less') }}</span>
            <span class="heatmap__key" data-level="0"></span>
            <span class="heatmap__key" data-level="1"></span>
            <span class="heatmap__key" data-level="2"></span>
            <span class="heatmap__key" data-level="3"></span>
            <span class="heatmap__key" data-level="4"></span>
            <span>{{ t('stats.more') }}</span>
          </div>
        </div>
        <div class="heatmap-layout">
          <div class="heatmap" role="img" :aria-label="t('stats.heatmapAria')">
            <span
              v-for="cell in heatmap.cells"
              :key="cell.key"
              class="heatmap__cell"
              :class="{ 'is-future': cell.future }"
              :data-level="cell.level"
              :title="cell.aria"
            ></span>
          </div>
          <div class="heatmap__summary">
            <div class="heatmap__stat">
              <span class="heatmap__stat-value">{{ formatNumber(heatmap.activeDays) }}</span>
              <span class="heatmap__stat-label">{{ t('stats.activeDays') }}</span>
            </div>
            <div class="heatmap__stat">
              <span class="heatmap__stat-value">{{ formatNumber(heatmap.words) }}</span>
              <span class="heatmap__stat-label">{{ t('stats.words') }}</span>
            </div>
            <div class="heatmap__stat">
              <span class="heatmap__stat-value">{{ formatNumber(streaks.current) }}</span>
              <span class="heatmap__stat-label">{{ t('stats.dayStreak') }}</span>
            </div>
          </div>
        </div>
      </div>

      <p v-if="!pages.length" class="stats-note">{{ t('stats.empty') }}</p>
    </template>
  </div>
</div>
`,
};
