"""Offline semantic parser for hash-pinned synthetic cases only. Never call a carrier."""
import hashlib, json, pathlib, urllib.request

fixtures = {
    11: ("e9f780047df4c47d453f3710d42170cf236235ddea0846d9d12e884c1d58119c", [1,17,18,19,25,26,27]),
    12: ("a4fb31119748927ad9def0dc607506126e5c882cb9ad863434d9bc498af032c6", [1]),
    13: ("1bb975c74700b75cb16966d92237b6081aa2d563a9a4fade9f973ef31650240b", [7,11,15,23,25,30]),
    14: ("25c065c7fc36930f6bcabd79b6f430768c5a2b29ccfb41932485eb323418d080", [1,21]),
}
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):
        return None

def generate(batch,last):
    prompt="""Parse these independent failed-delivery dialogues into compositional meanings. Two customer turns each, no acceptance yet. Translate the latest turn faithfully into compact English. Separate simultaneous goals. Distinguish the speaker from third-party advice, corrections from options, opt-out from refusal, and a prerequisite from an independent preference. Preserve relative date literally, uncertainty, negation and clock wording. Do not guess missing AM/PM. No decisions, no commands. For each input output one JSON object with English 'meaning', array 'goals' of short English phrases, and 'constraint' for any conditions or ambiguity (empty if none). Same order. Input:\n"""
    props={"meaning":{"type":"string"},"goals":{"type":"array","items":{"type":"string"}},"constraint":{"type":"string"}}
    schema={"type":"array","minItems":len(batch),"maxItems":len(batch),"items":{"type":"object","properties":props,"required":list(props),"additionalProperties":False}}
    payload=dict(model="gpt-oss:20b",think="low",stream=False,keep_alive="0s" if last else "2m",format=schema,
                 options=dict(num_ctx=3072,num_predict=1200,num_batch=128,temperature=0,seed=812),
                 prompt=prompt+json.dumps(batch,ensure_ascii=False))
    req=urllib.request.Request("http://127.0.0.1:11434/api/generate",json.dumps(payload).encode(),{"Content-Type":"application/json"})
    opener=urllib.request.build_opener(urllib.request.ProxyHandler({}),NoRedirect())
    with opener.open(req,timeout=240) as res:
        data=json.load(res)
    result=json.loads(data["response"])
    if len(result)!=len(batch):
        raise ValueError("incomplete semantic parse")
    return result,data["prompt_eval_count"]+data["eval_count"]

if __name__=="__main__":
    examples={}
    for n,(digest,indices) in fixtures.items():
        raw=pathlib.Path(__file__).with_name(f"frozen-{n}.tsv").read_bytes()
        if hashlib.sha256(raw).hexdigest()!=digest:
            raise ValueError("unexpected fixture")
        for i in indices:
            examples[f"{n}/{i}"]=raw.decode().splitlines()[i-1].split("\t")[2].split("|")
    total=0
    for start in range(0,len(examples),4):
        ids=list(examples)[start:start+4]
        results,tokens=generate([examples[k] for k in ids],start+4>=len(examples))
        total+=tokens
        for key,parsed in zip(ids,results):
            print(json.dumps(dict(case=key,**parsed),ensure_ascii=False),flush=True)
    print(json.dumps({"tokens":total}))
