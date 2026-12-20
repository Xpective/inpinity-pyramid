// Exercise the actual snapshot event handler without a browser or network.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const root = path.join(__dirname, "../../explorer");
const html = fs.readFileSync(path.join(root, "index.html"), "utf8");
const script = fs.readFileSync(path.join(root, "modules/live.js"), "utf8");
class Element {
  children = [];
  textContent = "";
  append(...items) { this.children.push(...items); }
  replaceChildren(...items) { this.children = items; }
  addEventListener(name, fn) { this[name] = fn; }
  text() { return this.textContent + this.children.map(x => x.text()).join(" "); }
}
const elements = new Map([...html.matchAll(/id="([^"]+)"/g)].map(m => [m[1], new Element()]));
const document = {
  getElementById: id => elements.get(id),
  createDocumentFragment: () => new Element(),
  createElement: () => new Element(),
};
const entry = script.lastIndexOf("(() => {");
assert.ok(entry >= 0);
vm.runInNewContext(script.slice(entry), {document});
const input = elements.get("profile-file");
const output = elements.get("profile-output");
const address = "A".repeat(40);
async function load(data) {
  input.files = [{size: 100, text: async () => JSON.stringify(data)}];
  await input.change();
}
(async () => {
  const snapshot = {
    schema: "inpinity.validator-profile.v1", network: "inpinity-pyramid-1",
    sdk_height: 147, comet_height: 149, denom: "stake", bonded_units: "100000000",
    supply_units: "9007199254740993",
    window: {heights: [50, 149], last_set: {size: 1, largest_share: "1"},
      participation: {[address]: {commit: 100, active: 100, absent: 0, nil: 0}}},
    validators: {[address]: {operator: "test", power: "100", self_units: "100000000",
      external_units: "0", rounding_units: "0", rewards: {stake: {
        outstanding: "0.3", commission_included: "0.1", remaining: "0.2"}}}}
  };
  await load(snapshot);
  assert.match(output.text(), /9,007,199,254,740,993/);
  assert.ok(output.text().includes("0.3 / 0.1 / 0.2"));
  assert.ok(output.text().includes("100 / 100"));
  await load({...snapshot, sdk_height: 148});
  assert.equal(output.text(), "");
  assert.match(elements.get("profile-state").text(), /Could not read/);
  console.log("PASS snapshot import, exact units, commission, height mismatch and stale data removal");
})().catch(err => { console.error(err); process.exitCode = 1; });
