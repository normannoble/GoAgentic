#!/usr/bin/env python3
"""session-digest: what a Claude Code session said before its last compaction.

After an auto-compaction the agent holds only a summary of the early part of
its session. The transcript keeps every line, so the wrap reads this digest
(reference/session-end.md, Step 1) to lose nothing.

  session-digest.py --check [SESSION_ID]   exit 0 if the session compacted, 1 if not
  session-digest.py [SESSION_ID]           print the principal's messages and the
                                           agent's replies before the last compaction

SESSION_ID defaults to $CLAUDE_SESSION_ID, then $CLAUDE_CODE_SESSION_ID. It may
also be a path to the transcript (.jsonl). Tool calls, tool output, thinking
and subagent (sidechain) lines are left out. Exit 2: transcript not found.
Claude Code only; no dependencies.
"""
import glob
import json
import os
import re
import sys

MAX_CHARS = 4000  # per message; a long paste is cut, not dropped
REMINDER = re.compile(r"<system-reminder>.*?</system-reminder>", re.S)


def find_transcript(sid):
    if sid.endswith(".jsonl") and os.path.isfile(sid):
        return sid
    roots = []
    if os.environ.get("CLAUDE_CONFIG_DIR"):
        roots.append(os.environ["CLAUDE_CONFIG_DIR"])
    roots.append(os.path.join(os.path.expanduser("~"), ".claude"))
    for root in roots:
        hits = glob.glob(os.path.join(root, "projects", "*", sid + ".jsonl"))
        if hits:
            return max(hits, key=os.path.getmtime)
    return None


def text_of(content):
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "\n".join(b.get("text", "") for b in content
                         if isinstance(b, dict) and b.get("type") == "text")
    return ""


def main(argv):
    check = "--check" in argv
    args = [a for a in argv if a != "--check"]
    if any(a in ("-h", "--help") for a in args):
        print(__doc__.strip())
        return 0
    sid = args[0] if args else (os.environ.get("CLAUDE_SESSION_ID")
                                or os.environ.get("CLAUDE_CODE_SESSION_ID") or "")
    path = find_transcript(sid) if sid else None
    if not path:
        print(f"session-digest: no transcript for session {sid!r}", file=sys.stderr)
        return 2

    lines = []
    with open(path, encoding="utf-8") as f:
        for raw in f:
            try:
                lines.append(json.loads(raw))
            except ValueError:
                continue
    last = max((i for i, d in enumerate(lines)
                if d.get("type") == "system" and d.get("subtype") == "compact_boundary"),
               default=None)
    if check:
        print("compacted" if last is not None else "not compacted")
        return 0 if last is not None else 1
    if last is None:
        print("Not compacted: the whole session is still in context.")
        return 0

    out = []
    for d in lines[:last]:
        if d.get("isSidechain") or d.get("isMeta") or d.get("isCompactSummary"):
            continue
        role = d.get("type")
        if role not in ("user", "assistant"):
            continue
        text = REMINDER.sub("", text_of((d.get("message") or {}).get("content"))).strip()
        if not text:
            continue
        if len(text) > MAX_CHARS:
            text = text[:MAX_CHARS] + f" […cut, {len(text) - MAX_CHARS} more chars]"
        stamp = (d.get("timestamp") or "")[:16].replace("T", " ")
        who = "PRINCIPAL" if role == "user" else "AGENT"
        out.append(f"## {who} {stamp}\n{text}\n")
    print(f"# Before the last compaction ({len(out)} messages, transcript {path})\n")
    print("\n".join(out))
    return 0


if __name__ == "__main__":
    try:
        rc = main(sys.argv[1:])
        sys.stdout.flush()
        sys.exit(rc)
    except BrokenPipeError:  # piped into head: silence the flush at exit
        os.dup2(os.open(os.devnull, os.O_WRONLY), sys.stdout.fileno())
        sys.exit(0)
