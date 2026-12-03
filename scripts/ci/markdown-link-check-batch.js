#!/usr/bin/env node
'use strict';

// Batch the markdown link check over every changed page in one process.
//
// The per-page CLI re-fetched the same URL once per page, so a URL that
// appears on hundreds of pages was requested hundreds of times in one run
// and any single transport hiccup failed its page even though the same URL
// succeeded everywhere else. This script keeps markdown-link-check's
// extraction, ignore, alive-status and same-page anchor semantics exactly
// (same library, same config) and only deduplicates the network calls:
//
//   - one remote URL string is fetched at most once per run, and every
//     page containing it reuses that verdict;
//   - an in-flight fetch is shared instead of duplicated;
//   - a transport failure (Status: 0, e.g. socket hang up) is retried on
//     the URL itself with backoff, while a real HTTP failure (404, ...)
//     fails on its first attempt and its verdict is cached;
//   - relative and same-page "#anchor" links are never cached: they stay
//     page-local with the same per-page baseUrl the CLI passes (the page's
//     directory), and the anchor verdict still comes from the library.
//
// The output keeps the CLI's --quiet --verbose contract so the existing
// gate parsing (Status lines, transient vocabulary, dead-link errors and
// the exit code) is unchanged.

const fs = require('fs');
const path = require('path');

function usage(exitCode) {
    console.error('usage: markdown-link-check-batch.js [--config FILE] [--jobs N] [--attempts N] FILE...');
    process.exit(exitCode);
}

function parseArgs(argv) {
    const options = { config: '.markdown-link-check.json', jobs: null, attempts: null, files: [] };
    for (let i = 0; i < argv.length; i++) {
        const arg = argv[i];
        if (arg === '--config') {
            options.config = argv[++i];
        } else if (arg === '--jobs') {
            options.jobs = Number(argv[++i]);
        } else if (arg === '--attempts') {
            options.attempts = Number(argv[++i]);
        } else if (arg === '--help' || arg === '-h') {
            usage(0);
        } else if (arg.startsWith('--')) {
            console.error(`unknown option: ${arg}`);
            usage(2);
        } else {
            options.files.push(arg);
        }
    }
    if (options.jobs === null) {
        options.jobs = Number(process.env.LINK_CHECK_JOBS || 8);
    }
    if (options.attempts === null) {
        options.attempts = Number(process.env.LINK_RETRY_ATTEMPTS || 3);
    }
    if (!Number.isInteger(options.jobs) || options.jobs < 1) {
        console.error(`invalid --jobs value: ${options.jobs}`);
        usage(2);
    }
    if (!Number.isInteger(options.attempts) || options.attempts < 1) {
        console.error(`invalid --attempts value: ${options.attempts}`);
        usage(2);
    }
    if (options.files.length === 0) {
        usage(2);
    }
    return options;
}

// The transport vocabulary matches TRANSIENT_LINK_FAILURES in
// run-document-checks.py: a Status: 0 transport error is noise, an HTTP
// status is a real verdict.
const TRANSIENT = /ETIMEDOUT|ECONNRESET|EAI_AGAIN|socket hang up/i;
const REMOTE = /^https?:\/\//i;

const options = parseArgs(process.argv.slice(2));

const prefix = process.env.MARKDOWN_LINK_CHECK_PREFIX;
if (!prefix) {
    console.error('MARKDOWN_LINK_CHECK_PREFIX must point at the directory that npm installed markdown-link-check into');
    process.exit(2);
}

// Resolve the pinned markdown-link-check and its link-check dependency from
// the private prefix, then wrap the cached link-check module before the
// library loads it: markdown-link-check keeps calling the same module, and
// every remote request now flows through the per-run verdict cache.
const linkCheckId = require.resolve('link-check', { paths: [prefix] });
const markdownLinkCheckId = require.resolve('markdown-link-check', { paths: [prefix] });
const realLinkCheck = require(linkCheckId);

const verdicts = new Map(); // link -> {err, result}
const inflight = new Map(); // link -> Promise<{err, result}>

let running = 0;
const waitingForSlot = [];

function acquireSlot() {
    return new Promise((resolve) => {
        if (running < options.jobs) {
            running += 1;
            resolve();
        } else {
            waitingForSlot.push(resolve);
        }
    });
}

function releaseSlot() {
    running -= 1;
    const next = waitingForSlot.shift();
    if (next) {
        running += 1;
        next();
    }
}

function fetchOnce(link, opts) {
    return acquireSlot().then(() => new Promise((resolve) => {
        let settled = false;
        try {
            realLinkCheck(link, opts, (err, result) => {
                if (settled) {
                    return; // link-check promises one callback; ignore a second one
                }
                settled = true;
                resolve({ err, result });
            });
        } catch (err) {
            if (settled) {
                return;
            }
            settled = true;
            resolve({ err, result: undefined });
        }
    })).finally(releaseSlot);
}

function sleep(seconds) {
    return new Promise((resolve) => setTimeout(resolve, seconds * 1000));
}

// Backoff mirrors the checker's own retry budget: three attempts, 2s then 5s.
// LINK_RETRY_BACKOFF overrides the delays for the regression tests.
function backoffSeconds(attempt) {
    const delays = String(process.env.LINK_RETRY_BACKOFF || '2,5')
        .split(',').map((value) => Number(value));
    return delays[Math.min(attempt - 1, delays.length - 1)];
}

function errorText(err) {
    return String((err && err.message) || err || '');
}

async function fetchWithRetry(link, opts) {
    let outcome;
    for (let attempt = 1; attempt <= options.attempts; attempt++) {
        outcome = await fetchOnce(link, opts);
        // link-check reports a transport failure as an err on the result
        // (Status: 0) rather than as its callback error argument, so both
        // places carry the transient vocabulary.
        const transient = TRANSIENT.test(
            `${errorText(outcome.err)} ${errorText(outcome.result && outcome.result.err)}`);
        if (!transient) {
            return outcome; // success, or a verdict that is not transport noise
        }
        if (attempt < options.attempts) {
            console.error(`  Network failure, retrying (${attempt}/${options.attempts}) in ${backoffSeconds(attempt)}s for ${link}`);
            await sleep(backoffSeconds(attempt));
        }
    }
    return outcome; // persistent transport failure: cached and reported like any dead link
}

function cachedLinkCheck(link, opts, callback) {
    if (!REMOTE.test(link)) {
        realLinkCheck(link, opts, callback);
        return;
    }
    const verdict = verdicts.get(link);
    if (verdict) {
        setImmediate(() => callback(verdict.err, verdict.result));
        return;
    }
    let task = inflight.get(link);
    if (!task) {
        task = fetchWithRetry(link, opts);
        inflight.set(link, task);
        task.then((outcome) => {
            inflight.delete(link);
            verdicts.set(link, outcome);
        }, () => {
            inflight.delete(link);
        });
    }
    task.then(
        (outcome) => callback(outcome.err, outcome.result),
        (err) => callback(err),
    );
}

// Copy every property (LinkCheckResult, ...) so the library sees the module
// it expects, then swap the cached exports before markdown-link-check loads.
require.cache[linkCheckId].exports = Object.assign(cachedLinkCheck, realLinkCheck);
const markdownLinkCheck = require(markdownLinkCheckId);

let config = {};
try {
    config = JSON.parse(fs.readFileSync(options.config, 'utf8'));
} catch (err) {
    console.error(`cannot read the link check config ${options.config}: ${err.message}`);
    process.exit(2);
}

function pageOpts(file) {
    // markdown-link-check mutates opts.headers per link, so every page gets
    // its own shallow copy of the shared run configuration. baseUrl and
    // projectBaseUrl follow the CLI exactly: the page's directory resolves
    // relative and #anchor links, and the cwd resolves {{BASEURL}}.
    const resolved = path.resolve(file);
    return {
        baseUrl: process.platform === 'win32'
            ? 'file://' + path.dirname(resolved).replace(/\\/g, '/')
            : 'file://' + path.dirname(resolved),
        projectBaseUrl: process.platform === 'win32'
            ? 'file:///' + process.cwd().replace(/\\/g, '/')
            : 'file://' + process.cwd(),
        timeout: config.timeout,
        open_timeout: config.open_timeout,
        retryOn429: config.retryOn429,
        retryCount: config.retryCount,
        fallbackRetryDelay: config.fallbackRetryDelay,
        aliveStatusCodes: config.aliveStatusCodes,
        ignorePatterns: config.ignorePatterns,
        httpHeaders: config.httpHeaders,
        replacementPatterns: config.replacementPatterns,
    };
}

function checkPage(file) {
    let markdown;
    try {
        markdown = fs.readFileSync(file, 'utf8');
    } catch (err) {
        return Promise.reject(new Error(`cannot read ${file}: ${err.message}`));
    }
    return new Promise((resolve, reject) => {
        markdownLinkCheck(markdown, pageOpts(file), (err, results) => {
            if (err) {
                reject(err);
            } else {
                resolve(results);
            }
        });
    });
}

async function main() {
    const pageResults = new Array(options.files.length);
    const errors = [];
    const queue = options.files.map((file, index) => ({ file, index }));
    const workerCount = Math.min(options.jobs, options.files.length);

    async function worker() {
        let item;
        while ((item = queue.shift()) !== undefined) {
            try {
                pageResults[item.index] = await checkPage(item.file);
            } catch (err) {
                errors.push(`${item.file}: ${err.message}`);
            }
        }
    }
    await Promise.all(Array.from({ length: workerCount }, worker));

    let failedPages = 0;
    options.files.forEach((file, index) => {
        const results = pageResults[index];
        if (!results) {
            return;
        }
        const dead = results.filter((result) => result.status === 'dead');
        if (dead.length === 0) {
            return;
        }
        failedPages += 1;
        dead.forEach((result) => {
            if (result.err) {
                console.log(`  [✖] ${result.link} → Status: ${result.statusCode} ${result.err}`);
            } else {
                console.log(`  [✖] ${result.link} → Status: ${result.statusCode}`);
            }
        });
        console.error(`  ERROR: ${dead.length} dead link${dead.length === 1 ? '' : 's'} found in ${file} !`);
        dead.forEach((result) => {
            console.log(`  [✖] ${result.link} → Status: ${result.statusCode}`);
        });
    });

    if (errors.length > 0) {
        errors.forEach((message) => console.error(`  ERROR: ${message}`));
        process.exit(2);
    }

    console.error(`  ${options.files.length} page${options.files.length === 1 ? '' : 's'} checked, ${verdicts.size} unique remote URL${verdicts.size === 1 ? '' : 's'} fetched.`);
    process.exit(failedPages > 0 ? 1 : 0);
}

main().catch((err) => {
    console.error(err && err.stack ? err.stack : err);
    process.exit(2);
});
