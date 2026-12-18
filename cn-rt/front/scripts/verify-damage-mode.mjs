import assert from "node:assert/strict";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { createServer, transformWithEsbuild } from "vite";
import { createRenderer } from "vue";
import { compileScript, parse } from "vue/compiler-sfc";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const component = "/src/components/CombatDamageModeControl.vue";
const server = await createServer({
    configFile: false, root, logLevel: "error",
    server: { middlewareMode: true, hmr: false, ws: false },
    optimizeDeps: { noDiscovery: true, include: [] },
    resolve: { alias: { "@": path.join(root, "src") } },
    plugins: [{
        name: "mode-dialog-setup",
        async transform(source, id) {
            if (!id.endsWith(component)) return;
            const { descriptor } = parse(source, { filename: id });
            const script = compileScript(descriptor, { id: "mode-dialog" });
            return transformWithEsbuild(script.content, id + ".ts", { loader: "ts" });
        },
    }],
});

const originalFetch = globalThis.fetch;
const tick = () => new Promise(resolve => setImmediate(resolve));
const requests = [];
let deviceRequests = 0;
const state = { mode: "estimate", privateConfigReady: true };
globalThis.fetch = async (url, options) => {
    if (url === "/api/cn149_device_code") {
        deviceRequests++;
        return Response.json({ deviceCode: "test-device" });
    }
    assert.equal(url, "/api/cn149_damage_mode");
    if (options.method === "PUT") {
        const body = JSON.parse(options.body);
        requests.push(body);
        if (body.reuseSaved && !state.privateConfigReady) return new Response(null, { status: 409 });
        if (body.activation) state.privateConfigReady = true;
        state.mode = body.mode;
    }
    return Response.json(state);
};

let ui, app;
try {
    const { default: dialog } = await server.ssrLoadModule(component);
    // Run the real setup, mounted hook and watchers without a browser or a local profile.
    const renderer = createRenderer({ createComment: () => ({}), insert() {}, remove() {} });
    app = renderer.createApp({
        setup() {
            ui = dialog.setup({}, { expose() {} });
            return () => null;
        },
    });
    app.mount({});
    await tick();
    const open = async () => {
        ui.open.value = true;
        await tick();
        assert.equal(ui.step.value, "source");
        assert.deepEqual(ui.setting.value, state);
    };
    const reuse = async () => {
        const count = requests.length;
        ui.selectRaw(false);
        assert.equal(ui.step.value, "risk");
        assert.equal(ui.canReuse.value, true);
        assert.equal(requests.length, count);
        await ui.confirmRisk();
        await tick();
        assert.equal(ui.open.value, false);
        assert.equal(state.mode, "raw");
        assert.deepEqual(requests.at(-1), { mode: "raw", riskAccepted: true, reuseSaved: true });
        assert.equal(deviceRequests, 0);
    };

    await open();
    await reuse();
    await open();
    ui.selectRaw(false); // Already using raw. No new consent or activation needed.
    await tick();
    assert.equal(ui.open.value, false);
    assert.equal(requests.length, 1);
    await open();
    await ui.saveMode("estimate");
    assert.deepEqual(requests.at(-1), { mode: "estimate" });
    await reuse();

    await open();
    await ui.saveMode("estimate");
    ui.selectRaw(false);
    state.privateConfigReady = false; // Saved configuration disappeared during consent.
    await ui.confirmRisk();
    assert.equal(state.mode, "estimate");
    assert.equal(ui.step.value, "activation");
    assert.equal(deviceRequests, 1);
    assert.ok(ui.error.value);
    ui.activation.value = " test-input ";
    await ui.saveMode("raw");
    await tick();
    assert.deepEqual(requests.at(-1), { mode: "raw", riskAccepted: true, activation: "test-input" });
    assert.equal(ui.activation.value, "");

    await open();
    ui.selectRaw(true); // Manual replacement is still possible.
    await ui.confirmRisk();
    assert.equal(ui.step.value, "activation");
    ui.resetForm();
    assert.equal(ui.canReuse.value, true);
    state.privateConfigReady = false;
    state.mode = "estimate";
    await ui.load();
    ui.selectRaw(false);
    await ui.confirmRisk();
    assert.equal(ui.step.value, "activation");
    assert.equal(ui.canReuse.value, false);
    console.log("Damage source consent, saved activation, switching, replacement and recovery passed");
} finally {
    globalThis.fetch = originalFetch;
    app?.unmount();
    await server.close();
}
