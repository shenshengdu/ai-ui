#!/usr/bin/env python3
"""Write the HK / A-share analysis skill into ai-ui's Skills table and adjust the
existing US skills so they hand HK / A-share questions over to it.

Default is a dry run: it only prints what would change. Add --apply to write.
Before writing it makes a full copy of the database next to it (ai-ui.db.bak-<time>).
All changes go in one transaction: if any expected text is not found exactly once,
nothing is written.

    sudo python3 import-skills.py /opt/ssd-ai/ai-ui/backend/data/ai-ui.db            # dry run
    sudo python3 import-skills.py /opt/ssd-ai/ai-ui/backend/data/ai-ui.db --apply
"""
import argparse
import datetime
import os
import re
import sqlite3
import sys
import uuid

HERE = os.path.dirname(os.path.abspath(__file__))
NEW_SKILLS = ["ah-stock-analysis.md"]

# (skill name, old text, new text): old text must occur exactly once in that skill's content
CONTENT_EDITS = [
    ("us-stock-analysis",
     "- A 股、港股等非美股代码不适用本 SOP，告诉用户本流程只覆盖美股。",
     "- A 股、港股代码（如 0700.HK、600519.SH、腾讯、茅台）不适用本 SOP：改为读取 `ah-stock-analysis` 技能并照其执行（同一对话已读过就直接执行）。"),
    ("stock-valuation",
     "本技能只覆盖美股。",
     "本技能只覆盖美股；港股、A 股（如 0700.HK、600519.SH）改为读取 `ah-stock-analysis` 技能，按其中的 C 类估值回答。"),
    ("stock-news",
     "本技能只覆盖美股。",
     "本技能只覆盖美股；港股、A 股（如 0700.HK、600519.SH）改为读取 `ah-stock-analysis` 技能，按其中的 D / D+ / H 类回答（公告来自港交所披露易、巨潮资讯）。"),
    ("stock-technical",
     "A 股、港股目前没有估值、基本面模型，用户问时如实说明。",
     "A 股、港股的估值、基本面、公告或综合分析问题，改为读取 `ah-stock-analysis` 技能。"),
    ("investment-judgement",
     "只做分析和建议，买不买由用户自己决定。",
     "只做分析和建议，买不买由用户自己决定。\n"
     "本技能只覆盖美股（依赖 QQQ 200 日均线和 IBKR 账户）：用户问港股、A 股能不能买时如实说明研判只覆盖美股，可以提供研究报告或概要分析（读取 `ah-stock-analysis`）。"),
]

CONTENT_EDITS += [
    ("us-stock-analysis",
     "- 输出前执行“最终完整性检查”：如果 E 综合研究缺少十二节中的任何一节，或第十一节缺少 11.1–11.4，必须先补齐后再输出。",
     "- **数据来源不是美股 SEC 时照写来源**：外国公司（ADR、20-F / 40-F）的基本面或估值，平台可能改用港股（如贝壳 2423.HK）或本地上市地（如丰田 7203.T、阿斯麦 ASML.AS，Yahoo 季度财报）的数据，返回里会带 `source_listing` 与 `source_reason`；外币财报按汇率折美元的，估值返回的说明里写了汇率与市值口径。第二节（基本面）、第四节（估值）开头各用一句话写明数据来源与原因（照引平台的说明，不改数字和日期），第十二节数据说明再写一次；这类数据的金额、股价按其本地口径（港元、人民币、日元等），不得与美股 ADR 股价混算或换算；估值显示“不适用”时照写平台给的原因，不自行估算倍数。\n"
     "- 输出前执行“最终完整性检查”：如果 E 综合研究缺少十二节中的任何一节，或第十一节缺少 11.1–11.4，必须先补齐后再输出。"),
    ("stock-valuation",
     "- 估值只描述价格相对模型参考指标的位置，不代表公司质量，也不预测涨跌，不转成买卖信号或目标价。多只股票只逐项并列原始结果，不排名、不评谁更便宜。",
     "- 估值只描述价格相对模型参考指标的位置，不代表公司质量，也不预测涨跌，不转成买卖信号或目标价。多只股票只逐项并列原始结果，不排名、不评谁更便宜。\n"
     "- 外国公司（ADR）的估值返回里带 `source_listing` / `source_reason`（改用港股或本地上市地数据）或汇率折算说明时，在第一行之后用一句话写明数据来源与原因，照引平台说明；本地口径的金额、股价不与美股 ADR 股价混算；“不适用”时照写原因。"),
]

# (skill name, sentence appended to the description if missing)
DESC_APPENDS = [
    ("us-stock-analysis", "港股、A 股改用 ah-stock-analysis。"),
    ("stock-valuation", "港股、A 股改用 ah-stock-analysis。"),
    ("stock-news", "港股、A 股改用 ah-stock-analysis。"),
]


def parse_skill(path):
    text = open(path, encoding="utf-8").read()
    m = re.match(r"---\n(.*?)\n---\n+", text, re.S)
    if not m:
        sys.exit(f"{path}: missing front matter")
    meta = dict(line.split(":", 1) for line in m.group(1).splitlines() if ":" in line)
    name, desc = meta["name"].strip(), meta["description"].strip()
    return name, desc, text[m.end():].strip() + "\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("db")
    ap.add_argument("--user", default="sshen")
    ap.add_argument("--apply", action="store_true")
    a = ap.parse_args()
    if not os.path.exists(a.db):
        sys.exit(f"database not found: {a.db}")

    con = sqlite3.connect(a.db)
    cur = con.cursor()
    rows = {n: [i, d, c] for i, n, d, c in cur.execute(
        "SELECT id, name, description, content FROM Skills WHERE user = ?", (a.user,))}
    if not rows:
        sys.exit(f"user {a.user!r} has no skills in this database")

    plan, problems = [], []
    for fn in NEW_SKILLS:
        name, desc, content = parse_skill(os.path.join(HERE, fn))
        if name in rows:
            if rows[name][1] != desc or rows[name][2] != content:
                plan.append(("update", name, desc, content))
            else:
                print(f"= {name}: already up to date")
        else:
            plan.append(("insert", name, desc, content))

    for name, old, new in CONTENT_EDITS:
        if name not in rows:
            problems.append(f"{name}: skill not found")
            continue
        body = rows[name][2]
        if new in body:
            print(f"= {name}: edit already applied")
            continue
        n = body.count(old)
        if n != 1:
            problems.append(f"{name}: expected text found {n} times: {old[:40]}…")
            continue
        rows[name][2] = body.replace(old, new)
        plan.append(("edit", name, rows[name][1], rows[name][2]))

    for name, extra in DESC_APPENDS:
        if name not in rows:
            problems.append(f"{name}: skill not found")
            continue
        if extra in rows[name][1]:
            continue
        rows[name][1] = rows[name][1].rstrip() + extra
        plan.append(("describe", name, rows[name][1], rows[name][2]))

    if problems:
        print("Nothing written. Problems:")
        for p in problems:
            print("  -", p)
        sys.exit(1)
    if not plan:
        print("Nothing to change.")
        return
    for kind, name, *_ in plan:
        print(f"{'+' if kind == 'insert' else '~'} {kind:8s} {name}")
    if not a.apply:
        print("\nDry run. Run again with --apply to write.")
        return

    backup = f"{a.db}.bak-{datetime.datetime.now():%Y%m%d-%H%M%S}"
    dst = sqlite3.connect(backup)
    con.backup(dst)
    dst.close()
    print(f"backup: {backup}")

    with con:
        for kind, name, desc, content in plan:
            if kind == "insert":
                con.execute("INSERT INTO Skills (id, name, description, content, user) VALUES (?, ?, ?, ?, ?)",
                            (str(uuid.uuid4()), name, desc, content, a.user))
            else:
                con.execute("UPDATE Skills SET description = ?, content = ? WHERE name = ? AND user = ?",
                            (desc, content, name, a.user))
    print(f"written: {len(plan)} change(s)")


if __name__ == "__main__":
    main()
