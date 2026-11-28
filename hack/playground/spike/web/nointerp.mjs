import { readFileSync } from "node:fs";
const t0 = performance.now();
await import(process.argv[2]);           // wasm_exec.js defines globalThis.Go
const go = new Go();
const { instance } = await WebAssembly.instantiate(readFileSync(process.argv[3]), go.importObject);
go.run(instance);
const t1 = performance.now();
const src = "# svc\nname: api # n\nports: [80, 443]\nbase: &b {retries: 3}\nprod: {<<: *b}\n";
for (const f of ["toJSON", "decode", "ast", "colorize"]) {
  const r = globalThis.goyaml[f](src);
  console.log(f, JSON.stringify(r.error ?? r.out).slice(0, 120));
}
console.log(`instantiate+init ${(t1 - t0).toFixed(0)} ms, calls ${(performance.now() - t1).toFixed(1)} ms`);
process.exit(0);
