import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


COMMON = Path(__file__).resolve().parents[2] / "common"


class MemberFactCheck(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.state = Path(tmp.name).resolve() / ".steamai-vnext"
        self.member = self.state / "members" / "editor"
        self.member.mkdir(parents=True)
        (self.member / "CLAUDE.md").write_text("# Member", encoding="utf-8")
        self.marker = self.state / "CLAUDE.md"
        self.marker.write_text(
            "## 项目速查\n### 任务路由\n- 不转发\n### 易错事实\n- 读总额列\n"
            "### 已证伪\n- 旧版反例\n## Commander 交接\n- 私有断点\n", encoding="utf-8-sig")
        self.script = self.state / "pack-snapshot/common/tooling/member_fact_check.py"
        self.script.parent.mkdir(parents=True)
        shutil.copyfile(COMMON / "tooling" / self.script.name, self.script)
        guide = (COMMON / "policies/context-budget.md").read_text(encoding="utf-8")
        self.hooks = json.loads(guide.split("```json\n")[1].split("```")[0])["hooks"]

    def invoke(self, kind, message, *, cwd=None, raw=None, **fields):
        entry = self.hooks[kind][0]
        if kind == "PreToolUse":
            self.assertEqual(entry["matcher"], "^SendMessage$")
        hook = entry["hooks"][0]
        args = [sys.executable, *hook["args"][:-1], str(self.script)]
        event = dict(hook_event_name=kind, cwd=str(self.member))
        if kind == "Stop":
            event.update(last_assistant_message=message)
        else:
            event.update(tool_name="SendMessage", tool_input={"message": message}, last_assistant_message="已报")
        event.update(fields)
        result = subprocess.run(args, cwd=cwd or self.member, input=raw or json.dumps(event).encode(),
                                capture_output=True, check=True, timeout=hook["timeout"])
        self.assertFalse(result.stderr)
        return json.loads(result.stdout) if result.stdout else None

    def test_both_channels_require_sources_and_show_only_short_notes(self):
        claim = "根因已定 [对口径 §规则:3] [对读数 §表:8]"
        stop = self.invoke("Stop", claim)
        self.assertEqual(stop["decision"], "block")
        send = self.invoke("PreToolUse", claim)["hookSpecificOutput"]
        self.assertEqual(send["permissionDecision"], "deny")
        self.assertEqual(send["hookEventName"], "PreToolUse")
        self.assertEqual(stop["reason"], send["permissionDecisionReason"])
        for text in ("对证伪", "读总额列", "旧版反例"):
            self.assertIn(text, stop["reason"])
        for text in ("私有断点", "不转发"):
            self.assertNotIn(text, stop["reason"])
        for kind in self.hooks:
            self.assertIsNone(self.invoke(kind, claim + " [对证伪 §反例:2]"))
            self.assertIsNone(self.invoke(kind, "修法 [对口径 §规则:3]"))
            self.assertTrue(self.invoke(kind, "修法 [对口径 §x]"))
            self.assertTrue(self.invoke(kind, "修法 [对口径 §文件:节或行]"))

    def test_not_a_scheduler_or_a_permission_grant(self):
        self.assertIsNone(self.invoke("Stop", "根因", stop_hook_active=True))
        self.assertIsNone(self.invoke("PreToolUse", "根因", tool_name="Read"))
        self.assertIsNone(self.invoke("PreToolUse", None, tool_input={"notify_when_idle": True}))
        self.assertIsNone(self.invoke("Stop", "根因", cwd=self.state.parent))
        self.assertIsNone(self.invoke("Stop", "根因", raw=b"{bad"))
        for text in ("本单已交", "立即停，勿派修法", "已停笔，根因未核", "待核：根因并不明确", "撤回：旧根因"):
            self.assertIsNone(self.invoke("PreToolUse", text))
        self.marker.write_text("## Commander 交接\n## 项目速查\n### 已证伪\n- 交接中的旧样例", encoding="utf-8")
        self.assertIn("暂无", self.invoke("Stop", "根因")["reason"])
