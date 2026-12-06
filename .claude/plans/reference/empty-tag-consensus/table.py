import json, sys
cases=json.load(open("cases.json"))
srcs=["perlref","libfyaml","yamlstar","yaml.v3","go-yaml","hsyaml"]
ans={}
for s in srcs:
    ans[s]=[json.loads(l)["answer"] for l in open(f"ans-{s}.jsonl")]
def pick(ctx,v):
    if ctx in ("value","flow","quoted"): return v.get("k","<no k>") if isinstance(v,dict) else v
    if ctx=="entry": return v[0] if isinstance(v,list) else v
    if ctx=="root": return v
    if ctx=="key":
        return "{"+", ".join(f"{k!r}" for k in v)+"}" if isinstance(v,dict) else v
def cell(s,ctx,a):
    if a["verdict"]!="accept":
        return "ERR: "+(a.get("message") or a.get("error") or a["verdict"])[:45]
    if s=="perlref":
        ev=[e for e in a.get("events",[]) if e.startswith("=VAL <") or e.startswith("+MAP <") or e.startswith("+SEQ <")]
        return "ok "+(ev[0] if ev else "")
    js=a.get("json") or []
    if not js: return "ok (no value)"
    try: v=json.loads(js[0])
    except Exception: return "raw "+js[0][:40]
    return json.dumps(pick(ctx,v))
print("| ctx | doc | "+" | ".join(srcs)+" |")
print("|---|---|"+"---|"*len(srcs))
for i,(ctx,t,src) in enumerate(cases):
    print(f"| {ctx} | `{src.strip().replace(chr(10),' ⏎ ')}` | "+" | ".join(cell(s,ctx,ans[s][i]).replace("|","\\|") for s in srcs)+" |")
