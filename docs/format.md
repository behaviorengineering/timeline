# Event file format

The `timeline` command reads a folder of Markdown event files, one file per event, and writes four data files from them: a newest-first list as JSON and as Markdown, one file per ISO week, and an index of the weeks. This page is the contract for all of them, so a repo can write event files that follow it even without the command.

The sample event files in [`testdata/samples/events/`](../testdata/samples/events/) follow this page. The tests build them and compare the result with [`out-codes/`](../testdata/samples/out-codes/), built without display names, and [`out-names/`](../testdata/samples/out-names/), built with [`actors.yaml`](../testdata/samples/actors.yaml).

## Each event is one Markdown file in the events folder

The command walks the events folder and its subfolders and reads every file that ends in `.md`. It leaves out folders named `archive`, folders whose name starts with a dot, and files named `README.md` or `INDEX.md`, so a repo can keep old events and notes beside the live ones.

An event file has an optional front block, a heading, a few labelled lines and then sections:

```markdown
---
viewer:
  title: Project kickoff with the design team
  channel: meeting
  actors: [ANA, BEN]
  patterns: [planning]
---

# Event

Date: 2026-11-30 (Monday)
Time: 10:00 AM
People: Ana Ruiz (ANA), Ben Okafor (BEN)
Channel: Meeting room 2

## What happened

Ana opened the project and Ben walked the team through the first designs.
```

## Every event needs a date

The command takes the date from the `Date:` line when the file has one, and otherwise from a `YYYY-MM-DD` prefix on the file name, such as `2026-12-07-design-review.md`. A weekday in brackets after the date is allowed, and the build ignores it.

A file with neither is an error. The `validate` command reports it and exits non-zero, while `build` leaves the file out of the list and names it on standard error, so one unfinished note does not stop a build. A `Date:` line that names a day the calendar does not have, such as `2026-02-30`, is also an error for `validate`.

The `Time:` line adds a wall-clock time to the date, and the command reads it only when a `Date:` line comes before it. It accepts `14:30`, `2:30 PM`, `2PM` and a range such as `11:00 AM - 11:25 AM`, where it keeps the start.

Dates and times are wall-clock values in one time zone. The zone is UTC unless the caller names another, such as `--zone Australia/Sydney`, and the command uses it to decide which day and which ISO week an event falls in.

## Dates in a file must agree with each other

`validate` checks two things that a reader would otherwise have to check by hand.

- **A weekday must match its date.** Anywhere in the file, a date followed by a weekday in brackets, such as `2026-12-04 (Friday)`, must name the day the calendar gives that date. Full names and short forms such as `Fri`, `Tue` and `Thurs` count, in any case. A note after a comma, hyphen, semicolon or dash inside the brackets is ignored, as in `(Wed, screenshots)`. Brackets that do not start with a day name, such as `(approx)`, are not checked.
- **A dated file name must match the header.** When the file name starts with a date and the header (everything before `## What happened`) names any date, one of these must hold: the header names the file's date, names a range that holds it (`2026-12-01 to 2026-12-05`, or the two dates joined by a dash), says `corrected date`, or carries a note about the file name, such as `File name: kept for old links`. A header that names no date is fine, because the file then takes its date from its name.

`build` does not run these checks, so a wrong weekday never stops a build.

## The command reads these fields, and every one is optional

The front block is YAML between two `---` lines, and the command reads only the keys under `viewer:`. A key in the front block wins over the matching line in the body.

| Front block key | Body line | What the command does with it |
| --- | --- | --- |
| `title` | `# Event - Title` | The event's title. With neither, the title is the file name without `.md`. |
| `channel` | `Channel:` or `Location/Channel:` | The channel, normalised as the next section shows. |
| `actors` | `People:` and a `## Actors` section | The actor codes, merged in that order with repeats removed. |
| (none) | `People:` | The people line as written, with actor codes turned into display names. |
| `patterns` | (none) | Tags for the event, kept in the order written. |
| `description` | (none) | A one-line description, passed through to the list. |
| `draft` | (none) | `true` keeps the event in the list and marks it as a draft. |
| `skip` | (none) | `true` leaves the file out of every output. |

The front block may carry other keys, such as `event_id`, `concepts`, `domains`, `evidence`, `slug`, `sender` and `recipients`. The command keeps them on the parsed event for library callers and never checks them, so a repo can add its own keys without breaking the contract.

## Actor codes are upper-case words

An actor code is an upper-case word that may contain digits and hyphens, such as `ANA` or `TEAM-LEAD`. On the `People:` line the command splits on commas and keeps each part that is a bare code, or the code in brackets after a name, as in `Ana Ruiz (ANA)`.

The command shows codes as they are unless the caller passes a display-name file with `--actors`. That file is YAML that maps each code to a name:

```yaml
ANA: Ana Ruiz
BEN: Ben Okafor
```

With that file, the title and the people line show `Ana Ruiz` where the file said `ANA`, and a code in brackets after a name drops out, so `Ana Ruiz (ANA)` reads `Ana Ruiz`. The `actors` list keeps the codes either way.

## Channels come from a short fixed list

The command maps the channel text to one of `call`, `email`, `teams`, `slack`, `meeting`, `written` or `other`. It looks for words in the text, so `video call` becomes `call`, `Meeting room 2` becomes `meeting` and `WhatsApp` becomes `slack`.

When the file names no channel, the command guesses one from words in the body, in this order: call, email, Teams, Slack, meeting, and `other` when none match.

## The summary comes from four sections

The command builds the event's body from the `## What happened` section, which comes first with no heading, and then the `## Exact words`, `## Why it matters` and `## Related` sections with their headings. Other sections, such as `## Next action`, stay in the file and out of the outputs.

The `summary` in the list is that body cut to 320 characters, with `...` at the end when the command had to cut it.

## The build writes four files inside the output folder

`timeline build --events DIR --out DIR` writes these files and nothing else, and it never changes the event files. The same event files, zone and display names always give the same bytes, so a repo can commit the output and use `timeline build --check` in CI to catch a stale copy.

The build rewrites only the files whose bytes change, and it removes a week file once no event falls in that week. It refuses an output folder inside the events folder, because the next build would read its own Markdown output back as events. `timeline build --dry-run` lists what a build would change and writes nothing.

| File | What it holds |
| --- | --- |
| `timeline.json` | Every dated event, newest first. |
| `timeline.md` | The same list as a Markdown table. |
| `weeks/YYYY-Www.md` | One file for each ISO week that has events, newest event first. |
| `weeks/INDEX.md` | The weeks, newest first, with each week's event count and file. |

### The list sorts by date, then time, then id

The command sorts events newest first by date, then by time, where an event with a time comes before an untimed event on the same day, and then by id in reverse order as a tiebreak. The `id` is the file name without `.md`.

`timeline.json` holds a version number, the date of the newest event, the count and the events. This is the first entry for the sample files, built without display names:

```json
{
  "version": 1,
  "updated": "2027-01-01",
  "count": 5,
  "events": [
    {
      "id": "2027-01-01-holiday-note",
      "title": "Holiday cover note",
      "date": "2027-01-01",
      "time": "09:15",
      "channel": "other",
      "people": "Cara Lim (CARA)",
      "actors": [
        "CARA"
      ],
      "path": "new-year/2027-01-01-holiday-note.md",
      "draft": false,
      "summary": "Cara wrote down who covers the project while the team is on leave.\n\n## Exact words\n\n\"Ana covers the first week and Ben the second.\""
    }
  ]
}
```

| Field | Meaning |
| --- | --- |
| `id` | The file name without `.md`. |
| `title` | The title, with display names in place of codes. |
| `date` | The event's day, `YYYY-MM-DD`. |
| `time` | The wall-clock time, `HH:MM` in 24-hour form. Left out when the event has no time. |
| `channel` | One of the seven channels. |
| `people` | The people line, with display names in place of codes. Left out when empty. |
| `actors` | The actor codes. Left out when empty. |
| `patterns` | The tags. Left out when empty. |
| `description` | The description from the front block. Left out when empty. |
| `path` | The file's path inside the events folder, with forward slashes. |
| `draft` | `true` when the front block marks the event as a draft. |
| `summary` | The body, cut to 320 characters. Left out when the body is empty. |

### The Markdown files share one table

`timeline.md` and every week file use the same table, one row per event in list order:

```markdown
| date | time | title | channel | actors | path |
| --- | --- | --- | --- | --- | --- |
| 2026-12-04 |  | Second workshop planning | call | Ana Ruiz, Cara Lim | 2026-12-04-workshop.md |
```

The `actors` column shows display names separated by commas, and an empty cell means the event has no value there. A `|` inside a value is written as `\|`, so it does not break the table.

Each Markdown file starts with a front block. In `timeline.md` it holds `updated`, the day of the newest event, and `count`. In a week file, `week` is the ISO week, and `updated` is the day of the newest event in that week rather than the day the command ran, which keeps the output the same from one run to the next:

```markdown
---
week: 2026-W49
updated: 2026-12-04
---

# Week 2026-W49
```

An ISO week belongs to the year that holds its Thursday, so `2027-01-01` falls in `2026-W53.md`.

### The index lists the weeks newest first

`weeks/INDEX.md` has a front block with `updated`, the day of the newest event, and one table row per week:

```markdown
| week | events | file |
| --- | --- | --- |
| 2026-W53 | 1 | [2026-W53.md](2026-W53.md) |
| 2026-W50 | 1 | [2026-W50.md](2026-W50.md) |
```

## The validate command checks files against this page

`timeline validate --events DIR` reads the same files as `build` and reports each file that breaks this page, one line per problem with the file's path. It reports a missing date, a `Date:` line that is not a real day, a weekday that does not match its date, a file name whose date the header does not support, and a front block that is not valid YAML. It exits non-zero when it finds a problem that is not a known todo, and writes nothing.

## A file can mark its problems as a known todo

A file whose problems cannot be fixed yet can carry one comment anywhere in the file:

```
<!-- timeline-validate: todo, the date is in the scanned original -->
```

`validate` still lists every problem in that file, each with the reason, and labels it a known todo. Known todos do not make `validate` exit non-zero. A mark with no reason after `todo` does not count, so the file's problems still fail. The comment works even when the front block is the broken part, and `build` ignores it.
