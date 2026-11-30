// Regression: the plant timeline must let you add a stage that exists before
// the plant's current stage (e.g. Germinating on a plant started in Veg).
// The entry is backdated so it does not replace the plant's current state.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '..', '..', 'web', 'static', 'js', 'plant.js'), 'utf8');

const STATUS_NAMES = [
    'Germinating', 'Planted', 'Seedling', 'Veg', 'Flower',
    'Drying', 'Curing', 'Success', 'Dead',
];
const STATUS_ID = Object.fromEntries(STATUS_NAMES.map((name, i) => [name, i + 1]));

function makeElement() {
    const el = {
        children: [],
        dataset: {},
        style: {},
        className: '',
        innerHTML: '',
        textContent: '',
        listeners: {},
        classes: new Set(),
        appendChild(child) { this.children.push(child); return child; },
        addEventListener(type, fn) { (this.listeners[type] ||= []).push(fn); },
    };
    el.classList = {
        add: (name) => el.classes.add(name),
        remove: (name) => el.classes.delete(name),
        contains: (name) => el.classes.has(name),
    };
    return el;
}

// Only the browser boundaries (DOM, time formatting, fetch, location) are
// faked; the timeline code under test is the script shipped to the browser.
function harness(currentStatusName, history) {
    const domReady = [];
    const posted = [];
    const reloads = [];
    const options = STATUS_NAMES.map((name, i) => {
        const el = makeElement();
        el.dataset = {
            statusId: String(STATUS_ID[name]),
            statusName: name,
            statusLabel: name,
            statusIndex: String(i),
        };
        return el;
    });

    const card = makeElement();
    card.dataset = {
        plantId: '1',
        loggedIn: 'true',
        currentStatusId: String(STATUS_ID[currentStatusName]),
        currentStage: currentStatusName.toLowerCase(),
        statusHistory: JSON.stringify(history),
        stageDays: '{}',
        growDays: '0',
        daysLabel: 'Days',
    };
    const track = makeElement();
    const totalDays = makeElement();
    const elements = {
        timelineCard: card,
        htlTrack: track,
        growthTotalDays: totalDays,
    };

    const document = {
        documentElement: { setAttribute() {} },
        addEventListener(type, fn) { if (type === 'DOMContentLoaded') domReady.push(fn); },
        createElement: makeElement,
        getElementById: (id) => elements[id] || null,
        querySelector: () => null,
        querySelectorAll: (selector) =>
            selector === '#plantStatusData .status-option' ? options : [],
        activeElement: null,
    };
    const window = {
        postStatus: async (plantId, statusId, date) => {
            posted.push({ plantId, statusId, date });
            return { updated: true, id: 99 };
        },
        location: { reload: () => reloads.push(true) },
    };
    const context = {
        document, window, console,
        location: window.location,
        IsleyTime: {
            toDate: (value) => {
                if (!value) return null;
                const d = new Date(value);
                return isNaN(d.getTime()) ? null : d;
            },
            // The test dates are UTC, so rendering them in "instance time"
            // without a shift keeps the expected values simple.
            toInput: (value) => value.toISOString().slice(0, 19),
            formatDate: () => 'Jan 1',
        },
        uiMessages: {
            t: (_key, fallback) => fallback,
            showToast() {},
        },
        bootstrap: { Modal: class { show() {} } },
    };
    vm.createContext(context);
    vm.runInContext(source, context);
    domReady.forEach((fn) => fn());

    function nodeFor(label) {
        return track.children.find((node) =>
            node.children.some((child) => child.className === 'htl-label' && child.textContent === label));
    }

    return {
        click: async (label) => {
            const node = nodeFor(label);
            assert.ok(node, `timeline should render ${label}`);
            for (const handler of node.listeners.click || []) await handler();
            await new Promise((resolve) => setImmediate(resolve));
        },
        posted,
        reloads,
    };
}

test('a plant started in Veg can add Germinating before its current state', async () => {
    const page = harness('Veg', [
        { id: 4, status_id: STATUS_ID.Veg, status: 'Veg', date: '2026-01-20T12:00:00Z' },
    ]);

    await page.click('Germinating');

    assert.equal(page.posted.length, 1, 'clicking the earlier stage should add it');
    assert.deepEqual(page.posted[0], {
        plantId: 1,
        statusId: STATUS_ID.Germinating,
        date: '2026-01-20T11:00:00', // one hour before the Veg entry
    });
    assert.equal(page.reloads.length, 1, 'the timeline should refresh with the new entry');
});

test('an earlier stage between two reached stages is placed between them', async () => {
    const germDate = '2026-01-01T12:00:00Z';
    const flowerDate = '2026-02-01T12:00:00Z';
    const page = harness('Flower', [
        { id: 1, status_id: STATUS_ID.Germinating, status: 'Germinating', date: germDate },
        { id: 5, status_id: STATUS_ID.Flower, status: 'Flower', date: flowerDate },
    ]);

    await page.click('Seedling');

    assert.equal(page.posted.length, 1, 'clicking the missing stage should add it');
    const expected = new Date((new Date(germDate).getTime() + new Date(flowerDate).getTime()) / 2)
        .toISOString().slice(0, 19);
    assert.equal(page.posted[0].date, expected);
    assert.equal(page.reloads.length, 1);
});
