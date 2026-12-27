"""Risk tests for spec 0053 on a scratch project. Prints a log."""
import json, subprocess, sys, time

OWNER = "MDQ6VXNlcjE3MDM2OQ=="


def gql(q, **v):
    args = ["gh", "api", "graphql", "-f", "query=" + q]
    for k, x in v.items():
        args += ["-F" if isinstance(x, int) else "-f", f"{k}={x}"]
    r = subprocess.run(args, capture_output=True, text=True)
    d = json.loads(r.stdout) if r.stdout else {}
    if r.returncode or d.get("errors"):
        raise RuntimeError(r.stdout + r.stderr)
    return d["data"]


def log(*a):
    print(*a, flush=True)


FIELDS = """fields(first:50){ nodes{ ... on ProjectV2Field{ id name dataType }
... on ProjectV2SingleSelectField{ id name dataType options{ id name color description } } } }"""


def fields(pid):
    d = gql("query($p:ID!){ node(id:$p){ ... on ProjectV2{ " + FIELDS + " } } }", p=pid)
    return {f["name"]: f for f in d["node"]["fields"]["nodes"] if f}


def item_ids(pid):
    d = gql("query($p:ID!){ node(id:$p){ ... on ProjectV2{ items(first:100){ nodes{ id } } } } }", p=pid)
    return [n["id"] for n in d["node"]["items"]["nodes"]]


def item_values(iid):
    d = gql("""query($i:ID!){ node(id:$i){ ... on ProjectV2Item{ fieldValues(first:20){ nodes{
... on ProjectV2ItemFieldNumberValue{ number field{ ... on ProjectV2FieldCommon{ name } } }
... on ProjectV2ItemFieldSingleSelectValue{ name optionId field{ ... on ProjectV2FieldCommon{ name } } } } } } } }""", i=iid)
    out = {}
    for n in d["node"]["fieldValues"]["nodes"]:
        if n and "field" in n:
            out[n["field"]["name"]] = n.get("number", n.get("name")), n.get("optionId")
    return out


def set_value(pid, iid, fid, value):
    gql("""mutation($p:ID!,$i:ID!,$f:ID!){ updateProjectV2ItemFieldValue(input:{projectId:$p,itemId:$i,fieldId:$f,value:%s}){ projectV2Item{ id } } }""" % value,
        p=pid, i=iid, f=fid)


def create_draft(pid, title):
    d = gql("mutation($p:ID!,$t:String!){ addProjectV2DraftIssue(input:{projectId:$p,title:$t,body:\"x\"}){ projectItem{ id } } }", p=pid, t=title)
    return d["addProjectV2DraftIssue"]["projectItem"]["id"]


def opts_input(opts):
    parts = []
    for o in opts:
        idp = f'id:"{o["id"]}",' if o.get("id") else ""
        parts.append(f'{{{idp}name:{json.dumps(o["name"])},color:{o["color"]},description:{json.dumps(o.get("description",""))}}}')
    return "[" + ",".join(parts) + "]"


def main():
    d = gql("mutation($o:ID!){ createProjectV2(input:{ownerId:$o,title:\"kobo setup test\"}){ projectV2{ id number public } } }", o=OWNER)
    p = d["createProjectV2"]["projectV2"]
    pid = p["id"]
    log("PROJECT", pid, "number", p["number"], "public", p["public"])
    try:
        run(pid)
    finally:
        if "--keep" not in sys.argv:
            gql("mutation($p:ID!){ deleteProjectV2(input:{projectId:$p}){ projectV2{ id } } }", p=pid)
            log("DELETED", pid)


def run(pid):
    f = fields(pid)
    log("DEFAULT FIELDS", sorted(f))
    log("DEFAULT STATUS", [(o["name"], o["id"], o["color"]) for o in f["Status"]["options"]])
    d = gql('mutation($p:ID!){ createProjectV2Field(input:{projectId:$p,dataType:NUMBER,name:"Spec"}){ projectV2Field{ ... on ProjectV2Field{ id } } } }', p=pid)
    spec = d["createProjectV2Field"]["projectV2Field"]["id"]
    status = f["Status"]

    # --- create.md: write right after Create; time until Items lists it.
    log("\n== create")
    items = []
    for n in range(5):
        t0 = time.monotonic()
        iid = create_draft(pid, f"{n:04d} · test")
        t_create = time.monotonic() - t0
        listed_now = iid in item_ids(pid)
        try:
            set_value(pid, iid, spec, "{number:%d}" % n)
            set_value(pid, iid, status["id"], '{singleSelectOptionId:"%s"}' % status["options"][0]["id"])
            wrote = "ok"
        except RuntimeError as e:
            wrote = "FAIL " + str(e)[:200]
        t_write = time.monotonic() - t0
        seen = None
        while time.monotonic() - t0 < 120:
            if iid in item_ids(pid):
                seen = time.monotonic() - t0
                break
            time.sleep(0.5)
        vals = item_values(iid)
        log(f"item {n}: create {t_create:.1f}s, listed right after create: {listed_now}, "
            f"writes: {wrote} by {t_write:.1f}s, in Items at: {seen if seen is None else round(seen,1)}s, values: {vals}")
        items.append(iid)

    # --- options.md: add an option with ids kept.
    log("\n== options")
    target = status["options"][-1]  # e.g. Done
    set_value(pid, items[0], status["id"], '{singleSelectOptionId:"%s"}' % target["id"])
    before = item_values(items[0])["Status"]
    log("item0 Status before", before)
    opts = [dict(o) for o in status["options"]]
    opts[0]["description"] = "changed description"
    opts[0]["color"] = "PURPLE"
    new = opts[:1] + [{"name": "Added", "color": "RED", "description": "new"}] + opts[1:]
    gql('mutation($f:ID!){ updateProjectV2Field(input:{fieldId:$f,singleSelectOptions:%s}){ projectV2Field{ ... on ProjectV2SingleSelectField{ id } } } }' % opts_input(new), f=status["id"])
    after_f = fields(pid)["Status"]["options"]
    log("options before", [(o["name"], o["id"]) for o in status["options"]])
    log("options after ", [(o["name"], o["id"], o["color"], o["description"]) for o in after_f])
    log("item0 Status after", item_values(items[0])["Status"])
    log("item1 Status after", item_values(items[1]).get("Status"))
    # Control: an option without id (an existing name) to see if the name alone keeps it.
    noid = [{k: v for k, v in o.items() if k != "id"} for o in after_f]
    gql('mutation($f:ID!){ updateProjectV2Field(input:{fieldId:$f,singleSelectOptions:%s}){ projectV2Field{ ... on ProjectV2SingleSelectField{ id } } } }' % opts_input(noid), f=status["id"])
    log("control, no ids: options", [(o["name"], o["id"]) for o in fields(pid)["Status"]["options"]],
        "item0 Status", item_values(items[0]).get("Status"))

    # --- rename.md
    log("\n== rename")
    d = gql('mutation($p:ID!){ createProjectV2Field(input:{projectId:$p,dataType:SINGLE_SELECT,name:"Size",singleSelectOptions:[{name:"S",color:GREEN,description:""},{name:"M",color:BLUE,description:""}]}){ projectV2Field{ ... on ProjectV2SingleSelectField{ id options{ id name } } } } }', p=pid)
    size = d["createProjectV2Field"]["projectV2Field"]
    set_value(pid, items[2], size["id"], '{singleSelectOptionId:"%s"}' % size["options"][1]["id"])
    log("before", item_values(items[2]).get("Size"))
    gql('mutation($f:ID!){ updateProjectV2Field(input:{fieldId:$f,name:"Depth"}){ projectV2Field{ ... on ProjectV2SingleSelectField{ id name } } } }', f=size["id"])
    v = item_values(items[2])
    log("after rename: Size", v.get("Size"), "Depth", v.get("Depth"), "field names", sorted(fields(pid)))

    # --- views.md
    log("\n== views")
    VIEWS = "views(first:20){ nodes{ id name layout fields(first:30){ nodes{ ... on ProjectV2FieldCommon{ name } } } verticalGroupByFields(first:3){ nodes{ ... on ProjectV2FieldCommon{ name } } } } }"
    def views():
        d = gql("query($p:ID!){ node(id:$p){ ... on ProjectV2{ " + VIEWS + " } } }", p=pid)
        return d["node"]["views"]["nodes"]
    log("default views", [(v["name"], v["layout"], [x["name"] for x in v["fields"]["nodes"]]) for v in views()])
    fl = fields(pid)
    vis = [fl["Title"]["id"], fl["Status"]["id"], spec, fl["Depth"]["id"]]
    for layout, name in [("BOARD_LAYOUT", "Board"), ("TABLE_LAYOUT", "Specs"), ("ROADMAP_LAYOUT", "Roadmap")]:
        conf = "" if layout == "ROADMAP_LAYOUT" else ",configuration:{visibleFieldIds:[%s]}" % ",".join(json.dumps(x) for x in vis)
        try:
            gql('mutation($p:ID!){ createProjectV2View(input:{projectId:$p,name:"%s",layout:%s%s}){ projectV2View{ id } } }' % (name, layout, conf), p=pid)
            log("created", name)
        except RuntimeError as e:
            log("create", name, "FAIL", str(e)[:300])
    first = views()[0]
    try:
        gql('mutation($v:ID!){ updateProjectV2View(input:{viewId:$v,name:"Renamed",layout:TABLE_LAYOUT,configuration:{visibleFieldIds:[%s]}}){ projectV2View{ id } } }' % ",".join(json.dumps(x) for x in reversed(vis)), v=first["id"])
        log("updated", first["name"])
    except RuntimeError as e:
        log("update FAIL", str(e)[:300])
    try:
        roadmap = [v for v in views() if v["name"] == "Roadmap"][0]
        gql('mutation($v:ID!){ updateProjectV2View(input:{viewId:$v,configuration:{visibleFieldIds:[%s]}}){ projectV2View{ id } } }' % json.dumps(vis[0]), v=roadmap["id"])
        log("roadmap visible fields: accepted")
    except Exception as e:
        log("roadmap visible fields FAIL", str(e)[:300])
    log("views after", [(v["name"], v["layout"], [x["name"] for x in v["fields"]["nodes"]], [x["name"] for x in v["verticalGroupByFields"]["nodes"]]) for v in views()])


main()
