"""Obtain and record a run-scoped independent review of complete case failures."""
from html import escape
import hashlib
import json
import re
import subprocess
import time

from acube_diagnostics import append_summary, redact


class CaseFailures(ValueError):
    def __init__(self, names):
        self.names = names
        super().__init__('AccTest returned a failed case result: ' + ', '.join(names))


def accepted(verdict, identity, batches):
    expected = {(b['taskId'], name) for b in batches for name in b['failedCases']}
    findings = verdict.get('findings')
    if (verdict.get('evidenceId') != identity or verdict.get('decision') != 'ACCEPT'
            or not isinstance(findings, list) or len(findings) != len(expected)):
        return False
    for finding in findings:
        if not isinstance(finding, dict):
            return False
        key = (finding.get('taskId'), finding.get('case'))
        if (not all(isinstance(v, str) for v in key) or key not in expected
                or finding.get('attribution') != 'UNRELATED'
                or not all(isinstance(finding.get(k), str) and finding[k].strip()
                           for k in ('failureEvidence', 'changeAnalysis'))):
            return False
        expected.remove(key)
    return not expected


def test_sources(head, batches):
    sources = {}
    for batch in batches:
        package = batch['package']
        for case in batch['failedCases']:
            if not re.fullmatch(r'TestAcc[A-Za-z0-9_]+', case):
                raise ValueError('Invalid test function name')
            pattern = '^func ' + case + r'\('
            files = subprocess.check_output(['git', 'grep', '-l', '-E', pattern, head,
                                             '--', package + '/*_test.go'], text=True).splitlines()
            if len(files) != 1:
                raise ValueError('Cannot identify unique source for ' + case)
            if files[0] not in sources:
                source = subprocess.check_output(['git', 'show', files[0]], text=True)
                if len(source) > 90000:
                    raise ValueError('Test source exceeds reviewer input for ' + case)
                sources[files[0]] = redact(source, 90000)
    return sources


def summary_text(value):
    # Treat log excerpts and reviewer prose as text inside the Markdown summary.
    value = redact(value, 30000, line_limit=30000)
    value = ' '.join(value.split())
    return re.sub(r'([\\`*_{}\[\]()#!|~])', r'\\\1', escape(value, quote=False))


def publish_review(record, batches):
    passed = record['status'] == 'accepted'
    findings = (record.get('verdict') or {}).get('findings')
    findings = findings if isinstance(findings, list) else []
    title = '门禁通过' if passed else '门禁阻塞'
    sections = []
    sections.append(f'\n### AccTest 独立复核 · {title}\n\n')
    if passed:
        sections.append(f'{len(findings)} 条失败用例经复核均与本次 MR 无关。原始测试结果仍计为失败。\n\n')
    else:
        sections.append('复核未能确认所有失败用例均可放行。\n\n')
    attribution_labels = {'UNRELATED': '与本次改动无关', 'RELATED': '与本次改动有关'}
    by_case = {(str(f.get('taskId')), str(f.get('case'))): f for f in findings if isinstance(f, dict)}
    cases = [(batch, name) for batch in batches for name in batch['failedCases']]
    for number, (batch, name) in enumerate(cases, 1):
        task = str(batch['taskId'])
        finding = by_case.get((task, name), {})
        attribution = attribution_labels.get(str(finding.get('attribution')), '证据不足或归因未确认')
        sections.append(f'#### ⚠️ {number}. {summary_text(name)}（ACube 任务 {summary_text(task)}）\n\n')
        error = batch.get('caseErrors', {}).get(name)
        if error:
            sections.append('**原始报错（ACube 日志摘录）**\n\n' + '\n'.join(
                '> ' + summary_text(line) + '  ' for line in error.splitlines() if line.strip()) + '\n\n')
        else:
            sections.append('**原始报错**　日志中缺少可定位到此用例的报错片段。\n\n')
        fields = {}
        for key in ('failureEvidence', 'changeAnalysis'):
            for line in str(finding.get(key) or '').splitlines():
                label, separator, value = line.partition('：')
                if separator and label.strip() not in fields:
                    fields[label.strip()] = value.strip()
        for heading, labels in [('为什么失败', ('失败步骤', '直接原因')),
                                ('为什么可以放行' if passed else '与本次改动的关系',
                                 ('MR 改动', '关联核查', '清理逻辑'))]:
            sections.append(f'**{heading}**\n\n')
            for label in labels:
                value = fields.get(label, '未提供结构化说明，详见完整复核回执。')
                sections.append(f'- **{label}**　{summary_text(value)}\n')
            sections.append('\n')
        conclusion = '可放行' if passed else '门禁阻塞'
        sections.append(f'**复核结论**　{attribution}，{conclusion}。\n\n')
        sections.append('**证据限制**　' + summary_text(fields.get('证据限制', '未提供，详见完整复核回执。')) + '\n\n')
    if record.get('error'):
        sections.append('**阻塞详情**　' + summary_text(record['error']) + '\n\n')
    execution = record.get('executionId')
    footer = f'复核执行 `{execution}`。' if execution else ''
    sections.append(f'{footer}完整日志证据与改动分析见制品 `acc-verdict.json`。\n\n')
    append_summary(''.join(sections), first=True)


def review(client, frozen, run_id, rows, batches, output, poll):
    record = {'status': 'blocked', 'mr': frozen['mergeRequestId'], 'run': run_id,
              'head': frozen['head'], 'base': frozen['base']}
    try:
        delta = subprocess.check_output(['git', 'diff', '--no-ext-diff', '--no-textconv',
                                         frozen['base'], frozen['head'], '--']).decode()
        if not delta.strip() or len(delta) > 80000:
            raise ValueError('Complete change exceeds reviewer input or is empty')
        evidence = {**record, 'diff': redact(delta, 80000), 'packages': rows, 'batches': batches,
                    'tests': test_sources(frozen['head'], batches),
                    'reportFormat': '每条 finding 必须按以下纯文本格式输出，换行使用实际换行。'
                                    'failureEvidence 前两行依次为“失败步骤：一句话”“直接原因：一句话”。'
                                    'changeAnalysis 前四行依次为“MR 改动：一句话”“关联核查：一句话”'
                                    '“清理逻辑：一句话”“证据限制：一句话”。每项建议 30 至 60 个汉字，'
                                    '六项合计约 200 至 300 字，保留影响判定的限制和不确定性，'
                                    '无清理改动时明确写无相关改动，无额外限制时写未发现其他证据缺口。'
                                    '字段标签必须原样输出，不加 Markdown。上述行之后用“详细证据：”'
                                    '另起一行保留完整日志、请求 ID 和逐项 diff 分析。'}
        body = json.dumps(evidence, ensure_ascii=False, sort_keys=True, separators=(',', ':'))
        if len(body.encode()) > 180000:
            raise ValueError('AccTest evidence exceeds reviewer input')
        identity = hashlib.sha256(body.encode()).hexdigest()
        receipt = client.call('POST', '/acctest/verdicts', {'evidence': body, 'idempotencyKey': identity})
        execution = receipt.get('executionId', '')
        if not isinstance(execution, str) or not re.fullmatch(r'[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}', execution):
            raise ValueError('Invalid reviewer execution receipt')
        record.update(evidenceId=identity, executionId=execution)
        deadline = time.monotonic() + 1800
        while time.monotonic() < deadline:
            answer = client.call('GET', '/acctest/verdicts/' + execution + '/' + identity)
            if answer.get('status') == 'PENDING':
                poll(15)
                continue
            record['executionStatus'] = answer.get('status')
            verdict = answer.get('verdict')
            if isinstance(verdict, dict):
                record['verdict'] = verdict
                if answer.get('status') == 'SUCCEEDED' and accepted(verdict, identity, batches):
                    record['status'] = 'accepted'
            if record['status'] != 'accepted':
                record['error'] = 'Independent review did not justify every failed case for this evidence'
            break
        else:
            record['error'] = 'Review timed out'
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        record['error'] = redact(error)
    text = json.dumps(record, ensure_ascii=False, indent=2)
    (output / 'diagnostics' / 'acc-verdict.json').write_text(text)
    publish_review(record, batches)
    print('AccTest independent review: ' + record['status'], flush=True)
    return record['status'] == 'accepted'
