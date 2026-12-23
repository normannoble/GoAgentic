# Scheduler gate. Reads the task register and prints what is due now.
#
#   gate.py REGISTER              ids of due headless tasks (Execution: direct | agent)
#   gate.py REGISTER --sessions   due session tasks, one per line: id|agent|ceiling|task (the task last, so it may hold a |)
#   gate.py REGISTER --stamp ID   set that task's Last run to now (tick.sh, after it starts a session)
#
# A session task is due from its scheduled time for SESSION_WINDOW minutes: a day
# session started hours late (after a sleep, or while Herdr or T3 was down) would
# surprise more than it helps.
import os, re, sys, datetime

SESSION_WINDOW = 180

path = sys.argv[1]
try:
    text = open(path, encoding="utf-8").read()
except FileNotFoundError:
    sys.exit(2)

now = datetime.datetime.now().astimezone()
tasks = re.split(r"^### ", text, flags=re.M)[1:]

def field(block, name):
    m = re.search(r"^- \*\*" + re.escape(name) + r":\*\*\s*(.+?)\s*$", block, re.M)
    return m.group(1).strip() if m else ""

def match(expr, value, lo, hi):
    if expr == "*":
        return True
    for part in expr.split(","):
        step = 1
        if "/" in part:
            part, step = part.split("/", 1); step = int(step)
        if part == "*":
            rng = range(lo, hi + 1)
        elif "-" in part:
            a, b = part.split("-", 1); rng = range(int(a), int(b) + 1)
        else:
            rng = range(int(part), int(part) + 1)
        if value in rng and (value - rng.start) % step == 0:
            return True
    return False

def parse_last(s):
    s = s.strip()
    if not s or s.lower() in ("never", "-", "—"):
        return None
    s = s.replace("Z", "+00:00")
    for fmt in ("%Y-%m-%dT%H:%M%z", "%Y-%m-%dT%H:%M:%S%z", "%Y-%m-%d %H:%M%z", "%Y-%m-%d"):
        try:
            d = datetime.datetime.strptime(s, fmt)
            return d if d.tzinfo else d.replace(tzinfo=now.tzinfo)
        except ValueError:
            pass
    return None

def stamp(tid):
    pat = re.compile(r"^### " + re.escape(tid) + r"[ \t]*$", re.M)
    m = pat.search(text)
    if not m:
        return 1
    nxt = re.search(r"^### ", text[m.end():], re.M)
    end = m.end() + nxt.start() if nxt else len(text)
    block = text[m.start():end]
    value = now.isoformat(timespec="minutes")
    new, n = re.subn(r"^(- \*\*Last run:\*\*).*$", lambda mm: mm.group(1) + " " + value, block, count=1, flags=re.M)
    if not n:
        new = block.rstrip("\n") + "\n- **Last run:** " + value + "\n" + block[len(block.rstrip("\n")) + 1:]
    tmp = path + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        f.write(text[:m.start()] + new + text[end:])
    os.replace(tmp, path)
    return 0

if sys.argv[2:3] == ["--stamp"] and len(sys.argv) == 4:
    sys.exit(stamp(sys.argv[3]))
want_sessions = sys.argv[2:3] == ["--sessions"]

due = []
for block in tasks:
    tid = block.split("\n", 1)[0].strip()
    if field(block, "Enabled").lower() != "true":
        continue
    is_session = field(block, "Execution").lower() == "session"
    if is_session != want_sessions:
        continue
    sched = field(block, "Schedule")
    m = re.search(r"`([^`]+)`", sched)
    if not m:
        continue
    parts = m.group(1).split()
    if len(parts) != 5:
        continue
    M, H, dom, mon, dow = parts
    cron_dow = (now.weekday() + 1) % 7  # cron: 0=Sun
    if not (match(dom, now.day, 1, 31) and match(mon, now.month, 1, 12) and match(dow, cron_dow, 0, 6)):
        continue
    # earliest scheduled time today
    h = int(H.split(",")[0].split("-")[0].split("/")[0]) if H != "*" else 0
    mi = int(M.split(",")[0].split("-")[0].split("/")[0]) if M != "*" else 0
    if (now.hour, now.minute) < (h, mi):
        continue
    if is_session and (now.hour * 60 + now.minute) - (h * 60 + mi) > SESSION_WINDOW:
        continue
    last = parse_last(field(block, "Last run"))
    if last is not None:
        last = last.astimezone(now.tzinfo)
        # One run per period. A list or range of days (1-5, 1,15) is a daily task
        # on those days, not a weekly or monthly one.
        several = (sum(match(dow, d, 0, 6) for d in range(7)) > 1 if dow != "*" else False) or \
                  (sum(match(dom, d, 1, 31) for d in range(1, 32)) > 1 if dom != "*" else False)
        if several:         # on several days of the week or month: daily
            same = last.date() == now.date()
        elif dow != "*":    # weekly-ish: same Mon-anchored week
            same = last.isocalendar()[:2] == now.isocalendar()[:2]
        elif dom != "*":    # monthly-ish
            same = (last.year, last.month) == (now.year, now.month)
        else:               # daily
            same = last.date() == now.date()
        if same:
            continue
    if is_session:
        agent = field(block, "Agent")
        if not agent or agent.startswith("<"):
            continue
        if field(block, "Autonomy ceiling").upper() in ("L1", "L2"):  # policies.md: never scheduled
            continue
        one = lambda v: re.sub(r"\s+", " ", v).strip()
        # fields are |-separated and the task is last, so only it may hold a |
        head = [one(v).replace("|", "/") for v in (tid, agent, field(block, "Autonomy ceiling"))]
        due.append("|".join(head + [one(field(block, "Task"))]))
    else:
        due.append(tid)

print("\n".join(due) if want_sessions else " ".join(due))
