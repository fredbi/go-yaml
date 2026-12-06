import base64, hashlib, json
tags = ["!!str","!!int","!!float","!!bool","!!null","!!binary","!!timestamp","!!map","!!seq","!!set","!!omap","!","!local"]
docs = []
for t in tags:
    docs.append(("value", t, f"k: {t}\nz: 1\n"))
for t in tags:
    docs.append(("entry", t, f"- {t}\n- 1\n"))
for t in tags:
    docs.append(("flow", t, f"{{k: {t}, z: 1}}\n"))
for t in ["!!str","!!int","!!bool","!!null"]:
    docs.append(("root", t, f"--- {t}\n"))
for t in ["!!str","!!int","!!float","!!bool","!!null"]:
    docs.append(("key", t, f"? {t}\n: v\n"))
for t in ["!!int","!!float","!!bool","!!null"]:
    docs.append(("quoted", t, f"k: {t} ''\n"))
with open("cases.json","w") as f: json.dump(docs,f)
with open("req.jsonl","w") as f:
    for ctx,t,src in docs:
        b=src.encode()
        f.write(json.dumps({"sha":hashlib.sha256(b).hexdigest(),"src":base64.b64encode(b).decode()})+"\n")
print(len(docs))
