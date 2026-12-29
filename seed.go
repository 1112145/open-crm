package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func (a *app) initialize(in M) {
	require(slug.MatchString(a.w), "Use a short, lowercase workspace ID.")
	require(in.s("name") != "" && in.s("company") != "", "Enter your name and workspace name.")
	a.person = uid()
	a.team = "Sales"
	a.role = "admin"
	a.cfg = decode(initial)
	a.exec("insert into workspaces(id,name,config,revision) values($1,$2,$3,1)", a.w, in.s("company"), initial)
	a.exec("insert into members(id,w,name,email,password,role,team) values($1,$2,$3,$4,$5,'admin','Sales')", a.person, a.w, in.s("name"), email(in.s("email")), password(in.s("password")))
	a.event("Workspace created", a.w, nil)
}
func cli(cmd string) {
	tx, e := db.Begin()
	check(e)
	defer tx.Rollback()
	a := app{tx: tx, w: env("WORKSPACE", "main")}
	a.initialize(M{"name": env("ADMIN_NAME", "Alex Morgan"), "company": env("WORKSPACE_NAME", "Northstar"), "email": os.Getenv("ADMIN_EMAIL"), "password": os.Getenv("ADMIN_PASSWORD")})
	if cmd == "seed" {
		a.seed()
	}
	if os.Getenv("BENCHMARK_FIXTURES") == "true" && cmd == "seed" {
		a.exec(`insert into records(id,w,kind,owner,body) select gen_random_uuid()::text,$1,'contact',$2,jsonb_build_object('name','Test person '||i,'email','person'||i||'@example.test','lifecycle','Lead','links','{}'::jsonb,'custom','{}'::jsonb) from generate_series(1,10000-(select count(*) from records where w=$1 and kind='contact')) i`, a.w, a.person)
		a.exec(`insert into records(id,w,kind,owner,body) select gen_random_uuid()::text,$1,'deal',$2,jsonb_build_object('name','Test deal '||i,'amount',i*1200,'pipeline','sales','stage','discovery','currency','USD','links','{}'::jsonb,'custom','{}'::jsonb) from generate_series(1,1000-(select count(*) from records where w=$1 and kind='deal')) i`, a.w, a.person)
	}
	check(tx.Commit())
	fmt.Println("Created workspace", a.w)
}
func (a *app) seed() {
	owners := []string{a.person}
	for i, name := range []string{"Mia Chen", "James Ellis", "Sofia Reyes"} {
		id := uid()
		a.exec("insert into members(id,w,email,name,role,team) values($1,$2,$3,$4,'rep','Sales')", id, a.w, fmt.Sprintf("sample%d@example.test", i), name)
		owners = append(owners, id)
	}
	companies := []string{"Forma Studio", "Orbit Labs", "Layers", "Acme Corp", "Nucleus", "Vertex", "Capsule", "Prism", "Summit", "Lattice", "Spherule", "FocalPoint", "Quotient", "Elasticity", "Aperture", "Brightworks", "Cobalt", "Mintlane"}
	people := []string{"Hana Lee", "Max Jensen", "Eli Wright", "Noah Khan", "Rita Evans", "Aisha Diaz", "Lucy Tan", "Oliver Hall", "Sam Reed", "Aria Bello", "Eva Hill", "Nina Bell", "Iris King", "Ben Price", "Ruby Wilson", "Ryan Kent", "Kai Hu", "Theo Lopez"}
	titles := []string{"Annual platform plan", "Team expansion", "Design partnership", "Enterprise rollout", "Analytics upgrade", "Regional pilot", "Support contract", "Workspace migration", "Cloud services", "API integration", "Global license", "Growth package", "Consulting services", "Operations suite", "Brand partnership", "Product launch", "Annual renewal", "Data migration"}
	amounts := []int{24000, 12500, 8900, 52000, 18600, 7500, 14500, 32000, 21000, 28000, 48000, 16800, 9600, 36000, 19500, 22400, 64000, 13200}
	types := []string{"Call", "Email", "Meeting", "Call", "To-do"}
	stages := []string{"discovery", "qualified", "proposal", "negotiation", "won", "lost"}
	days := []int{4, 9, 14, 21, 3, 7, 10, 6, 17, 8, 12, 19, 5, 28, 11, 2, 13, 25}
	for i, company := range companies {
		owner := owners[(i+i/4)%len(owners)]
		add := func(kind string, data M) string {
			return a.save(M{"kind": kind, "owner": owner, "body": decode(encode(data))}).s("id")
		}
		domain := strings.ReplaceAll(strings.ToLower(company), " ", "") + ".example"
		co := add("company", M{"name": company, "domain": domain, "industry": []string{"Technology", "Design", "Finance", "Retail"}[i%4], "size": "51–200", "external": "co-" + strconv.Itoa(i+1)})
		contact := add("contact", M{"name": people[i], "email": strings.ToLower(strings.Split(people[i], " ")[0]) + "@" + domain, "role": "Director", "source": "Website", "lifecycle": "Opportunity", "links": M{co: "Buyer"}, "primary": co})
		now := time.Now().UTC()
		dt := now.AddDate(0, 0, days[i])
		idx := []int{0, 1, 2, 3, 4, 0, 1, 2, 3, 4, 0, 1, 2, 3, 5, 0, 1, 5}[i]
		if idx >= 4 {
			dt = now.AddDate(0, 0, -days[i])
		}
		deal := add("deal", M{"name": titles[i], "amount": amounts[i] * 100, "close": dt.Format("2006-01-02"), "pipeline": "sales", "stage": stages[idx], "reason": map[bool]string{true: "Timing"}[idx == 5], "links": M{co: "Company", contact: "Contact"}})
		links := M{deal: "Deal", co: "Company", contact: "Contact"}
		add("activity", M{"name": "Discovery call", "type": "Call", "at": now.AddDate(0, 0, -days[i]).Format(time.RFC3339), "text": "Discussed priorities and rollout timeline with " + people[i] + ".", "outcome": "Connected", "links": links})
		if idx < 4 && i != 10 {
			due := now.AddDate(0, 0, []int{0, 1, -1, 3, 4, 0, 2}[i%7]).Add(time.Hour)
			add("task", M{"name": []string{"Follow up with ", "Send proposal to ", "Book a demo with ", "Review pricing with ", "Prepare notes for "}[i%5] + people[i], "type": types[i%5], "due": due.Format(time.RFC3339), "remind": -1, "priority": "Normal", "status": "Open", "links": links})
		}
	}
}
