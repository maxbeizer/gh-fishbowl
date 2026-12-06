package fishbowl

import "testing"

func TestFormatCount(t *testing.T) {
	cases := map[int]string{
		0: "0", 7: "7", 999: "999", 1000: "1k", 1500: "1.5k", 9900: "9.9k",
		12000: "12k", 47557: "47k", 120000: "120k", 1_200_000: "1.2M", 25_000_000: "25M",
	}
	for n, want := range cases {
		if got := formatCount(n); got != want {
			t.Errorf("formatCount(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestParseRepo(t *testing.T) {
	info, err := parseRepo([]byte(`{"forkCount":9523,"nameWithOwner":"cli/cli","stargazerCount":47557}`))
	if err != nil {
		t.Fatal(err)
	}
	if info.Name != "cli/cli" || info.Stars != 47557 || info.Forks != 9523 {
		t.Errorf("got %+v", info)
	}
	if _, err := parseRepo([]byte("not json")); err == nil {
		t.Error("no error for malformed JSON")
	}
}

func TestParsePRs(t *testing.T) {
	data := `[
	  {"number":1,"isDraft":false,"reviewDecision":"REVIEW_REQUIRED","statusCheckRollup":[]},
	  {"number":2,"isDraft":true,"reviewDecision":"","statusCheckRollup":[{"__typename":"CheckRun","status":"COMPLETED","conclusion":"FAILURE"}]},
	  {"number":3,"isDraft":false,"reviewDecision":"APPROVED","statusCheckRollup":[{"__typename":"CheckRun","status":"COMPLETED","conclusion":"SUCCESS"},{"__typename":"CheckRun","status":"COMPLETED","conclusion":"FAILURE"}]},
	  {"number":4,"isDraft":false,"reviewDecision":"APPROVED","statusCheckRollup":[{"__typename":"CheckRun","status":"IN_PROGRESS","conclusion":""}]},
	  {"number":5,"isDraft":false,"reviewDecision":"APPROVED","statusCheckRollup":[{"__typename":"CheckRun","status":"COMPLETED","conclusion":"SUCCESS"}]},
	  {"number":6,"isDraft":false,"reviewDecision":"CHANGES_REQUESTED","statusCheckRollup":[{"__typename":"CheckRun","status":"COMPLETED","conclusion":"SKIPPED"}]},
	  {"number":7,"isDraft":false,"reviewDecision":"","statusCheckRollup":[{"__typename":"StatusContext","state":"ERROR"}]},
	  {"number":8,"isDraft":false,"reviewDecision":"","statusCheckRollup":[{"__typename":"StatusContext","state":"PENDING"}]}
	]`
	prs, err := parsePRs([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	want := []PRState{PROpen, PRDraft, PRFailing, PRPending, PRApproved, PRChangesRequested, PRFailing, PRPending}
	if len(prs) != len(want) {
		t.Fatalf("got %d pull requests, want %d", len(prs), len(want))
	}
	for i, pr := range prs {
		if pr.Number != i+1 || pr.State != want[i] {
			t.Errorf("PR %d: got number %d state %d, want state %d", i+1, pr.Number, pr.State, want[i])
		}
	}
	for state, look := range prLooks {
		if sp := speciesNamed(look.species); sp.Kind != Swim {
			t.Errorf("state %d uses %s, which does not swim", state, look.species)
		}
	}
}
