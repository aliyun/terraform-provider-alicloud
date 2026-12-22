#!/usr/bin/env python3
"""Trusted CI bridge: no checkout/execution of MR code; token only in HTTP header."""
import html
import http.client
import itertools
import json
import os
import re
import socket
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from collections import Counter
from pathlib import Path

ORIGIN = 'https://acube.aliyun-inc.com'
# Only Jarvis task pages are rendered as evidence links; anything else stays escaped text.
EVIDENCE = re.compile(r'https://jarivs\.alibaba\.net/[A-Za-z0-9_-]+/tasks/[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}/')
DISMISSED = ('rejected', 'ignored')
FORMAL_INCREMENTAL = 'formal-introduced-v1'
HIGH_SEVERITIES = ('p0', 'p1')
STOCK_VERIFICATION = {'confirmed': '已确认', 'pending': '待核实', 'rejected': '未复现'}
STOCK_TRACKING = {'awaiting_source': '等待确认来源工作项', 'awaiting_merge': '修复 MR 合入后核对遗留项',
                  'rechecking_merge': '正在复核合入版本'}
STATES = {'rejected': '已驳回', 'ignored': '已忽略', 'adopted': '已采纳', 'verifying': 'Agent 实测中', 'queued': '等待后台实测',
          'needs_human': '待真人处置'}
VERDICTS = {'NOT_REPRODUCED': '实测未复现', 'REPRODUCED': '实测已复现', 'BLOCKED': '实测受阻'}
# People act on Code: ACube reads these replies under a finding's MR comment, answers there and reruns the check.
REPLY_GUIDE = '在 MR 的问题评论下回复即可处置：`采纳`、`驳回 理由`、`忽略 理由`、`重试`；需要 Sonus 时在 MR 评论 `/sonus`'
REPLY_RULES = ('默认无需操作：Agent 实测未复现的问题自动驳回，已复现的自动采纳并发到 MR 评论。'
               '能在 MR 上评论的人（含 MR 作者）都可以回复；`驳回`（误报）和 `忽略`（本 MR 不修）会放行本检查，须写理由，'
               'ACube 会记录理由和回复人，在评论下回执并自动重跑本检查。')
POLL_SECONDS = 30
REUSE_POLL_SECONDS = 60
# How long ACube may stay unavailable in a row, e.g. while preproduction redeploys, before the check fails.
UNAVAILABLE_WINDOW_SECONDS = 5 * 60
MAX_RETRY_DELAY_SECONDS = 20
RETRY_STATUSES = (429, 500, 502, 503, 504)
# AoneCI's own failure marker; CI failure readers (Jarvis read_ci_failure) keep only lines like these.
FAILURE_MARKER = 'HIGHLIGHT__[ERROR] '
MAX_FAILURE_FINDINGS = 5


class ReviewError(RuntimeError):
    """A failure whose kind is reported on the ACUBE_REVIEW_RESULT line."""
    kind = 'SERVICE_ERROR'


class MalformedReport(ReviewError):
    kind = 'MALFORMED_REPORT'


class ReviewTimeout(ReviewError):
    kind = 'TIMEOUT'


class ReviewSuperseded(ReviewError):
    kind = 'SUPERSEDED'


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise RuntimeError('Unexpected ACube redirect')


# Only literal server codes may reach CI output. Proxies, stack traces and request data are untrusted.
PERMANENT_REVIEW_ERRORS = frozenset({
    'review_report_too_large', 'review_report_invalid_top_level', 'review_manifest_mismatch',
    'review_retry_input_mismatch', 'review_evidence_manifest_mismatch', 'crm_catalog_manifest_mismatch',
    'crm_catalog_reuse_mismatch', 'review_repository_unsafe_path', 'review_repository_unsupported_file',
    'review_repository_entry_limit', 'review_repository_expanded_limit', 'git_output_limit',
})
SUPERSEDED_REVIEW_ERRORS = frozenset({
    'mr_head_changed', 'mr_base_changed', 'mr_revision_changed',
    'mr_not_open', 'mr_approval_changed',
})
KNOWN_REVIEW_ERRORS = PERMANENT_REVIEW_ERRORS | SUPERSEDED_REVIEW_ERRORS | {
    'Cannot verify changed files', 'Review backend unavailable', 'Formal review unavailable',
    'AI review unavailable', 'crm_catalog_invalid', 'crm_catalog_unavailable', 'review_release_unavailable',
    'review_reuse_source_unavailable', 'review_repository_timeout', 'review_admission_timeout',
    'review_preparation_timeout', 'code_api_response_too_large', 'code_api_transport_failed',
    'code_api_retry_exhausted', 'review_io_unavailable', 'review_storage_unavailable',
    'review_invalid_state', 'review_invalid_input', 'review_dependency_unavailable',
    'review_changed_files_unavailable', 'review_changed_files_incomplete',
    'review_metadata_unavailable', 'review_head_unavailable',
}


def review_error(exc):
    try:
        raw = exc.read(4097)
        if len(raw) <= 4096:
            data = json.loads(raw)
            detail = data.get('detail') if isinstance(data, dict) else None
            if isinstance(detail, str) and detail in KNOWN_REVIEW_ERRORS:
                return detail
    except (ValueError, TypeError, OSError, http.client.HTTPException, RecursionError):
        pass
    return None


def request(path, token, body=None, deadline=None, has_task=True):
    """Call ACube, waiting out a temporary outage such as a preproduction redeploy.

    RETRY_STATUSES answers, refused or dropped connections, timeouts, invalid HTTP status
    lines and truncated response bodies are retried with growing delays until ACube has
    been unavailable for UNAVAILABLE_WINDOW_SECONDS in a row, never past the review deadline.
    Each call starts a new window, so a later outage gets the full window again.
    Other HTTP statuses, redirects and invalid JSON fail at once.
    """
    data = None if body is None else json.dumps(body).encode()
    req = urllib.request.Request(ORIGIN + path, data=data, headers={
        'X-Provider-Run-Token': token, 'Content-Type': 'application/json'})
    give_up = time.monotonic() + UNAVAILABLE_WINDOW_SECONDS
    if deadline is not None:
        give_up = min(give_up, deadline)
    hint = 'check task in ACube' if has_task else 'review not started'
    last_detail = None
    for attempt in itertools.count(1):
        try:
            timeout = max(1, min(70, give_up - time.monotonic()))
            with urllib.request.build_opener(NoRedirect()).open(req, timeout=timeout) as response:
                raw = response.read(1024 * 1024 + 1)
                if len(raw) > 1024 * 1024:
                    raise RuntimeError('ACube response exceeds size limit')
                # A bounded HTTPResponse.read can return early without raising IncompleteRead.
                missing = getattr(response, 'length', None)
                if missing:
                    raise http.client.IncompleteRead(raw, missing)
                return json.loads(raw)
        except urllib.error.HTTPError as exc:
            failure, status = 'ACube HTTP %s; %s' % (exc.code, hint), 'HTTP %s' % exc.code
            detail = review_error(exc) if exc.code in (409, 503) else None
            if exc.code == 409 and detail in SUPERSEDED_REVIEW_ERRORS:
                raise ReviewSuperseded('ACube HTTP 409 %s; MR superseded, check latest revision' % detail) from None
            if detail:
                status += ' ' + detail
                last_detail = 'ACube %s; %s' % (status, hint)
                failure = last_detail
                if detail in PERMANENT_REVIEW_ERRORS:
                    raise RuntimeError(failure) from None
            if exc.code not in RETRY_STATUSES:
                raise RuntimeError(failure) from None
        except (urllib.error.URLError, socket.timeout, TimeoutError, ConnectionError,
                http.client.BadStatusLine, http.client.IncompleteRead):
            failure, status = 'ACube request timed out or unavailable', 'no response'
        remaining = give_up - time.monotonic()
        if remaining <= 0:
            raise RuntimeError(last_detail or failure)
        delay = min(5 * attempt, MAX_RETRY_DELAY_SECONDS, remaining)
        print('ACube unavailable (%s), attempt %d; retrying in %ds, giving up in %ds'
              % (status, attempt, delay, remaining), flush=True)
        time.sleep(delay)


def text(value):
    if not isinstance(value, str):
        value = json.dumps(value, ensure_ascii=False, indent=2)
    # Escape report text so findings cannot inject HTML/Markdown links into CI.
    value = html.escape(value)
    return re.sub(r'([\\`*{}\[\]()#+.!_|>~-])', r'\\\1', value)


def finding_id(finding, index):
    return str(finding.get('findingId') or finding.get('id') or ('F-%02d' % index))


def disposition(report, finding, index):
    """ACube's disposition of one finding; anything malformed counts as undecided."""
    marks = report.get('dispositions')
    mark = marks.get(finding_id(finding, index)) if isinstance(marks, dict) else None
    return mark if isinstance(mark, dict) else {}


def severity(finding):
    return str(finding.get('severity', '')).strip().lower()


def finding_scope(report, finding):
    if severity(finding) not in HIGH_SEVERITIES:
        return None
    if report.get('gatePolicy') != FORMAL_INCREMENTAL:
        return 'gate'
    # ACube generates carried findings from unresolved issues of this MR. They can omit prRelation.
    carried = finding.get('carriedFrom')
    if carried is not None:
        return 'gate' if isinstance(carried, str) and carried.strip() else 'invalid'
    relation = finding.get('prRelation')
    if relation in ('introduced', 'expanded', 'changed'):
        return 'gate'
    if relation == 'preexisting':
        return 'stock'
    if relation == 'unknown':
        return 'other'
    return 'invalid'


def blocking_findings(report):
    for index, finding in enumerate(report.get('findings') or [], 1):
        if isinstance(finding, dict) and finding_scope(report, finding) == 'gate':
            yield index, finding


def skip_reason(report):
    """ACube's own words for not running the review, e.g. that a digital human judged Sonus unnecessary."""
    for key in ('summary', 'reason'):
        if isinstance(report.get(key), str) and report[key].strip():
            return report[key].strip()
    return 'ACube 未说明跳过原因。'


def apply_ci_gate(report, review_kind='formal'):
    """Apply Provider policy to raw findings, including reused reports.

    A skip passes only with ACube's own success. ACube skips when no service code
    changed or, for AI review, when its rules, a digital human or sampling decide
    that Sonus need not run; until ACube decides, the report stays pending. P0/P1
    block unless ACube reports them rejected or ignored, either by a person
    or because an Agent verification did not reproduce them. A running Agent
    verification keeps the check pending. Annotation fields inside a finding never
    waive it, and a service failure never turns into a pass: the check passes only
    when ACube's own conclusion agrees.
    """
    result = dict(report)
    result['ciConclusion'] = report.get('conclusion', 'pending')
    if report.get('status') == 'skipped':
        if report.get('conclusion') != 'success':
            raise ReviewError('ACube 跳过了评审，但结论不是成功，不能放行；请重跑本检查，仍失败请联系 ACube 维护者。')
        result['ciConclusion'], result['resultKind'], result['gateMessage'] = 'success', 'SKIPPED', skip_reason(report)
        return result
    if report.get('status') != 'completed':
        if report.get('conclusion') == 'success':
            raise ReviewError('评审报告未完成，不能通过；请重跑本检查，并检查 ACube 任务状态。')
        return result
    findings = report.get('findings')
    if not isinstance(findings, list) or any(
            not isinstance(f, dict) or not isinstance(f.get('severity'), str)
            or severity(f) not in ('p0', 'p1', 'p2', 'p3') for f in findings):
        raise MalformedReport('评审报告缺少有效 findings/severity，无法判断 P0/P1；请检查 ACube 原始报告并重跑。')
    blocking, waiting, dismissed = [], [], []
    counts = Counter()
    for index, f in enumerate(findings, 1):
        scope = finding_scope(report, f)
        if scope == 'invalid':
            raise MalformedReport('P0/P1 发现 %s 的 prRelation 或 carriedFrom 缺失或无效，请核对原报告并重跑。'
                                  % token(finding_id(f, index)))
        if scope != 'gate':
            continue
        counts[severity(f)] += 1
        state = disposition(report, f, index).get('state')
        fid = finding_id(f, index)
        if state in DISMISSED:
            dismissed.append(fid)
        elif state == 'verifying' or (review_kind == 'formal' and state == 'queued'):
            waiting.append(fid)
        else:
            blocking.append(fid)
    service = report.get('conclusion')
    # Keep polling formal reviews while ACube still reports pending (planning or in-flight verifications).
    if (review_kind == 'formal' and service == 'pending' and blocking
            and (waiting or report.get('gatePolicy') == FORMAL_INCREMENTAL)):
        result['ciConclusion'], result['resultKind'] = 'pending', 'VERIFYING'
        if waiting:
            result['gateMessage'] = '已有 {n} 项确认阻断（{blocked}），继续等待其余 Agent 实测结论：{waiting}。'.format(
                n=len(blocking), blocked='、'.join(blocking), waiting='、'.join(waiting))
        else:
            result['gateMessage'] = '等待 ACube 完成分流和处置：' + '、'.join(blocking)
    elif blocking:
        result['blockingFindingIds'] = blocking
        result['ciConclusion'], result['resultKind'] = 'failure', 'FINDINGS_BLOCKED'
        result['gateMessage'] = (
            '评审阻断：P0 {p0} 项、P1 {p1} 项中有 {n} 项未驳回或忽略（{ids}）。'
            '确认是问题的，修复后推送新提交；误报在该问题的 MR 评论下回复 `驳回 理由`，'
            '本 MR 不修的回复 `忽略 理由`，实测失败或受阻的回复 `重试`。ACube 处理后会自动重跑本检查。').format(
                n=len(blocking), ids='、'.join(blocking), p0=counts['p0'], p1=counts['p1'])
    elif service == 'failure':
        result['ciConclusion'], result['resultKind'] = 'failure', 'SERVICE_ERROR'
        result['gateMessage'] = 'ACube 结论为失败，与门禁判定不一致，不能放行；请重跑本检查，仍失败请联系 ACube 维护者。'
    elif waiting or service == 'pending':
        result['ciConclusion'], result['resultKind'] = 'pending', 'VERIFYING'
        result['gateMessage'] = ('等待 Agent 实测结论：{ids}。未复现会自动驳回，已复现会自动采纳并发到 MR 评论。').format(
            ids='、'.join(waiting) or '处置同步中')
    elif service != 'success':
        result['ciConclusion'], result['resultKind'] = 'failure', 'SERVICE_ERROR'
        result['gateMessage'] = 'ACube 未给出有效结论，不能放行；请重跑本检查。'
    else:
        result['ciConclusion'], result['resultKind'] = 'success', 'PASSED'
        if dismissed:
            result['gateMessage'] = '通过：{n} 项 P0/P1 均已驳回或忽略（{ids}），合入前请复核下方处置人与理由。'.format(
                n=len(dismissed), ids='、'.join(dismissed))
    return result


def describe(mark):
    state = mark.get('state')
    if not isinstance(state, str) or not state:
        return None
    parts = [STATES.get(state, state)]
    actor = 'Agent 实测' if mark.get('actorType') == 'AGENT' else mark.get('actor')
    if isinstance(actor, str) and actor:
        parts.append(actor)
    if mark.get('verdict') in VERDICTS:
        parts.append(VERDICTS[mark['verdict']])
    if mark.get('commentId'):
        parts.append('已发到 MR 评论')
    return ' · '.join(parts)


def evidence(mark):
    url = mark.get('evidenceUrl')
    return url if isinstance(url, str) and EVIDENCE.fullmatch(url) else None


def render(report, url, label, head):
    if report.get('taskId'):
        url += '&' + urllib.parse.urlencode({'taskId': report['taskId']})
    skipped = report.get('resultKind') == 'SKIPPED'
    policy = ('**通过条件：ACube 判定无需评审而跳过；或评审完成，且每个 P0/P1 都已驳回或忽略'
              '（在 MR 评论下回复，或 Agent 实测未复现后自动驳回）。P2 不阻断。**')
    if report.get('gatePolicy') == FORMAL_INCREMENTAL:
        policy = '**通过条件：本 MR 引入、扩大、改变行为的 P0/P1 和延续的历史阻断项均已修复、驳回或忽略。存量 P0/P1 在后台实测，P2/P3 在本页展示。**'
    superseded = report.get('resultKind') == 'SUPERSEDED'
    failed_unstarted = report.get('status') == 'failed' and not report.get('taskId') and not superseded
    parts = ['# ' + label, '## ' + REPLY_GUIDE, REPLY_RULES, policy,
             '- 提交：`' + head + '`',
             '- 任务：' + text(report.get('taskId', '未创建' if (skipped or failed_unstarted or superseded) else '待创建')),
             '- 状态：' + text(report.get('status', 'pending')),
             '- CI 结论：' + text(report.get('ciConclusion', report.get('conclusion', 'pending'))),
             '- 次要入口：<a href="' + html.escape(url, quote=True) + '" target="_blank" rel="noopener noreferrer">ACube 评审报告 ↗</a>']
    if superseded:
        parts += ['## 处理指引', text('MR 已有新提交、基线已更新或状态已变更，本轮旧提交检查已过期；请查看最新提交的评审检查结果，无需排查 ACube 服务故障。')]
    elif report.get('gateMessage'):
        parts += ['## ' + ('跳过原因' if skipped else '处理指引'), text(report['gateMessage'])]
    elif failed_unstarted:
        parts += ['## 处理指引', text('评审尚未启动，CI 未获取到 ACube 任务（未创建或回执丢失）；请查看下方错误原因并重跑本检查，仍失败请联系 ACube 维护者。')]
    if 'ciConclusion' in report:
        parts += ['- ACube 原始结论：' + text(report.get('conclusion', 'pending'))]
    if report.get('reused'):
        parts += ['**复用历史报告：未重新运行评审。原报告保持不变，CI 按该报告当前的处置重新判定。**',
                  '- 原始 Base：' + text(report.get('baseSha', '')),
                  '- 原始 Head：' + text(report.get('headSha', '')),
                  '- 复用依据：' + text(report.get('reusePolicy', ''))]
    for key in ('summary', 'error', 'errorMessage'):
        # A skip already shows ACube's summary as its reason.
        if report.get(key) and not (skipped and key == 'summary'):
            parts += ['## ' + {'summary': '报告摘要', 'error': '执行错误', 'errorMessage': '执行错误'}[key], text(report[key])]
    findings = report.get('findings')
    # A skip or superseded run does not show finding counts or stale blocking items.
    if isinstance(findings, list) and not skipped and not superseded:
        findings = [f for f in findings if isinstance(f, dict)]
        if report.get('gatePolicy') == FORMAL_INCREMENTAL:
            scopes = Counter(finding_scope(report, f) for f in findings)
            summary = '纳入门禁的 P0/P1：%d 项 · 存量 P0/P1：%d 项' % (scopes['gate'], scopes['stock'])
            if scopes['other']:
                summary += ' · 其他归因 P0/P1：%d 项' % scopes['other']
            if scopes['invalid']:
                summary += ' · 归因无效 P0/P1：%d 项' % scopes['invalid']
            parts.append(summary)
        counts = Counter(severity(f) for f in findings)
        parts += ['## 评审发现 · P0 {p0} / P1 {p1} / P2 {p2} / P3 {p3}'.format_map(counts)]
        for index, f in enumerate(findings, 1):
            fid = finding_id(f, index)
            target = url + '&' + urllib.parse.urlencode({'finding': fid})
            link = html.escape(target, quote=True)
            parts += ['---', '### ' + text(severity(f).upper() or '?') + ' · ' + text(fid) + ' · ' + text(f.get('title', '未命名问题'))]
            mark = disposition(report, f, index)
            scope = finding_scope(report, f)
            if scope in ('stock', 'other'):
                parts += ['**本 MR 不阻断** · PR 关系 ' + text(f['prRelation'])]
            if scope == 'stock':
                verification = STOCK_VERIFICATION.get(mark.get('stockVerification'))
                if verification:
                    parts += ['**存量实测** · ' + verification]
                tracking = STOCK_TRACKING.get(mark.get('trackingState'))
                if tracking:
                    parts += ['**存量跟进** · ' + tracking]
                item_id = str(mark.get('workItemId', ''))
                if re.fullmatch(r'[1-9][0-9]*', item_id):
                    parts += ['[内部研发单 ' + item_id + '](https://aone.alibaba-inc.com/req/' + item_id + ')']
            state = describe(mark)
            if state:
                line = '**处置**：' + text(state)
                if evidence(mark):
                    line += ' · <a href="' + html.escape(evidence(mark), quote=True) + '" target="_blank" rel="noopener noreferrer">实测记录 ↗</a>'
                parts += [line]
                if mark.get('reason'):
                    parts += ['<details><summary>处置理由</summary>\n\n' + text(mark['reason']) + '\n\n</details>']
            for key in ('difference', 'description'):
                if f.get(key):
                    parts += ['**关键差异**', text(f[key])]
                    break
            parts += ['<a href="' + link + '" target="_blank" rel="noopener noreferrer">在 ACube 查看本条 ↗</a>']
            for key, name in [('description', '问题与影响'), ('rule', '规则'), ('preconditions', '触发条件'),
                              ('expectedResult', '预期'), ('actualResult', '实际'),
                              ('reasoning', '证据与论证'), ('reproduceSteps', '复现步骤'), ('reproduceResult', '复现结果')]:
                if f.get(key):
                    value = f[key]
                    body = '\n'.join('- ' + text(item) for item in value) if isinstance(value, list) else text(value)
                    parts += ['<details><summary>' + name + '</summary>\n\n' + body + '\n\n</details>']
    return '\n\n'.join(parts) + '\n'


def publish(report, url, label, head):
    md = render(report, url, label, head)
    Path(os.environ.get('AONE_CI_SUMMARY_MD', 'review-summary.md')).write_text(md, encoding='utf-8')
    summary = os.environ.get('AONE_CI_SUMMARY')
    if summary:
        target = url + '&' + urllib.parse.urlencode({'taskId': report['taskId']}) if report.get('taskId') else url
        record = {'name': '查看 ACube 评审报告 →', 'value': label, 'url': target}
        Path(summary).write_text('CUSTOM=' + json.dumps(record, ensure_ascii=False) + '\n', encoding='utf-8')
    Path('review-report.json').write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding='utf-8')


def token(value):
    return re.sub(r'[^A-Za-z0-9_.:/-]', '_', str(value))[:200] or '_'


def result_lines(report, kind, reason=None):
    """Stable result lines so digital humans can act on the check without the BUC-only report page.

    Digital humans read a failed check through the Jarvis SCM tool read_ci_failure, which keeps only
    error-formatted lines, the last 8 per step, each up to 360 characters, and AoneCI appends one
    failure line after this script. A failure therefore prints at most 6 lines, all carrying AoneCI's
    error marker: the findings that still block, then the result line last.
    """
    failed = kind not in ('PASSED', 'SKIPPED')
    findings = []
    if kind != 'SUPERSEDED':
        for index, f in blocking_findings(report):
            mark = disposition(report, f, index)
            if failed and mark.get('state') in DISMISSED:
                continue
            if kind == 'FINDINGS_BLOCKED' and finding_id(f, index) not in report['blockingFindingIds']:
                continue
            fields = ['id=' + token(finding_id(f, index)), 'severity=' + token(str(f.get('severity')).strip().upper()),
                      'state=' + token(mark.get('state') or 'undecided')]
            for key, name in (('actorType', 'actor'), ('verdict', 'verdict'), ('commentId', 'comment')):
                if mark.get(key):
                    fields.append(name + '=' + token(mark[key]))
            if evidence(mark):
                fields.append('evidence=' + evidence(mark))
            findings.append('ACUBE_FINDING ' + ' '.join(fields))
    if failed and len(findings) > MAX_FAILURE_FINDINGS:
        more = len(findings) - MAX_FAILURE_FINDINGS + 1
        findings = findings[:MAX_FAILURE_FINDINGS - 1] + ['ACUBE_FINDING more=%d see=summary' % more]
    summary = 'ACUBE_REVIEW_RESULT kind=' + kind + (' reason=' + token(reason)[:120] if reason else '')
    prefix = FAILURE_MARKER if failed else ''
    return [prefix + line[:340] for line in findings + [summary]]


def print_result(report, kind, reason=None):
    for line in result_lines(report, kind, reason):
        print(line, flush=True)


def announce(report, previous):
    """Print the gate message once per change instead of on every poll."""
    message = report.get('gateMessage')
    if message and message != previous:
        # ACube's text, such as a skip reason, stays on one line so it cannot pose as a result line.
        print(' '.join(str(message).split()), flush=True)
    return message or previous


def wait(deadline, seconds):
    if time.monotonic() + seconds > deadline:
        raise ReviewTimeout('Review deadline exceeded')
    time.sleep(seconds)


def valid_reuse(receipt, head, mr):
    return (receipt.get('status') == 'completed' and receipt.get('ciHeadSha') == head
            and receipt.get('mr') == int(mr) and receipt.get('reusePolicy') == 'review-content-v1'
            and re.fullmatch(r'review_[0-9a-f]{32}', receipt.get('taskId', ''))
            and re.fullmatch(r'[0-9a-f]{40}', receipt.get('headSha', ''))
            and isinstance(receipt.get('findings'), list)
            and receipt.get('conclusion') in ('success', 'failure', 'pending'))


def main():
    kind = os.environ['ACUBE_REVIEW_KIND']
    mr, head, run = os.environ['ACUBE_MR'], os.environ['ACUBE_HEAD'], os.environ['ACUBE_CI_RUN']
    if kind not in ('formal', 'ai') or not re.fullmatch(r'[1-9][0-9]*', mr) or not re.fullmatch(r'[0-9a-f]{40}', head) or not re.fullmatch(r'[0-9]{1,32}', run):
        raise RuntimeError('Missing or invalid MR CI context')
    label = 'ACube 形式化评审' if kind == 'formal' else 'ACube AI 评审'
    url = ORIGIN + '/buc/terraform/resource-review?mr=' + mr + '&view=' + kind
    report = {'status': 'pending'}
    publish(report, url, label, head)
    try:
        token_value = os.environ['ACUBE_PROVIDER_RUN_TOKEN']
        if len(token_value) < 32:
            raise RuntimeError('ACube CI credential missing')
        path = '/api/v1/provider_runs/ci-reviews/' + kind
        body = {'mr': int(mr), 'headSha': head, 'runId': run, 'contentReuseVersion': 'review-content-v1'}
        deadline = time.monotonic() + 7 * 3600
        receipt = request(path, token_value, body, deadline=deadline, has_task=False)
        message = None
        while receipt.get('reused') is True:
            if not valid_reuse(receipt, head, mr):
                raise RuntimeError('Invalid content reuse receipt')
            report = apply_ci_gate(receipt, kind)
            publish(report, url, label, head)
            message = announce(report, message)
            print('Reused review task=' + receipt['taskId'] + ' originalHead=' + receipt['headSha']
                  + ' conclusion=' + str(report['ciConclusion']), flush=True)
            if report['ciConclusion'] in ('success', 'failure'):
                print_result(report, report.get('resultKind', 'SERVICE_ERROR'))
                return 0 if report['ciConclusion'] == 'success' else 1
            # Agent verification of the reused report is still running. The same run asks again;
            # ACube re-validates reuse and returns the latest dispositions.
            wait(deadline, REUSE_POLL_SECONDS)
            receipt = request(path, token_value, body, deadline=deadline, has_task=bool(report.get('taskId')))
        if receipt.get('status') == 'skipped':
            # ACube decided at once not to run the review and started no task, e.g. no service code changed.
            if receipt.get('conclusion') != 'success' or receipt.get('headSha') != head or receipt.get('mr') != int(mr):
                raise RuntimeError('Invalid skipped review receipt')
            report = apply_ci_gate(receipt, kind)
            publish(report, url, label, head)
            announce(report, message)
            print_result(report, 'SKIPPED')
            return 0
        task_id = receipt.get('taskId', '')
        if not re.fullmatch(r'review_[0-9a-f]{32}', task_id):
            raise RuntimeError('Invalid task receipt')
        report['taskId'] = task_id
        print(label + ' task=' + task_id + ' head=' + head, flush=True)
        while True:
            report = request(path + '/' + task_id + '?' + urllib.parse.urlencode({'mr': mr, 'headSha': head}), token_value,
                             deadline=deadline)
            if report.get('taskId') != task_id or report.get('headSha') != head:
                raise RuntimeError('Report identity mismatch')
            report = apply_ci_gate(report, kind)
            publish(report, url, label, head)
            message = announce(report, message)
            conclusion = report.get('ciConclusion')
            print('Review status=' + str(report.get('status')) + ' conclusion=' + str(conclusion), flush=True)
            if conclusion in ('success', 'failure'):
                print_result(report, report.get('resultKind', 'SERVICE_ERROR'))
                return 0 if conclusion == 'success' else 1
            if conclusion != 'pending':
                raise RuntimeError('Unknown review conclusion')
            wait(deadline, POLL_SECONDS)
    except Exception as exc:
        failure = exc.kind if isinstance(exc, ReviewError) else 'SERVICE_ERROR'
        report.update(status='failed', conclusion='failure', ciConclusion='failure', errorMessage=str(exc), resultKind=failure)
        publish(report, url, label, head)
        print(str(exc), file=sys.stderr)
        print_result(report, failure, str(exc))
        return 1

if __name__ == '__main__':
    sys.exit(main())
