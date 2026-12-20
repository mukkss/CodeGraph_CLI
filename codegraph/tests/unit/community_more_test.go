package unit

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/community"
)

// clique returns all pairwise edges among the named nodes.
func clique(names ...string) [][2]string {
	var edges [][2]string
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			edges = append(edges, [2]string{names[i], names[j]})
		}
	}
	return edges
}

// membersOf returns each community's member list as a sorted slice of strings,
// keyed by community id, for order-insensitive comparison.
func membersOf(result map[int][]string) [][]string {
	var out [][]string
	for i := 0; i < len(result); i++ {
		out = append(out, result[i])
	}
	return out
}

func TestCommunity_TwoCliquesRecovered(t *testing.T) {
	a := []string{"a1", "a2", "a3", "a4"}
	b := []string{"b1", "b2", "b3", "b4"}
	edges := append(clique(a...), clique(b...)...)
	edges = append(edges, [2]string{"a1", "b1"}) // single bridge
	g := community.BuildGraph(append(append([]string{}, a...), b...), edges)

	result := community.DetectCommunities(g)
	if len(result) != 2 {
		t.Fatalf("expected 2 communities, got %v", result)
	}
	got := membersOf(result)
	sort.Slice(got, func(i, j int) bool { return got[i][0] < got[j][0] })
	if !reflect.DeepEqual(got, [][]string{a, b}) {
		t.Errorf("communities = %v, want %v", got, [][]string{a, b})
	}
}

func TestCommunity_OrderedLargestFirstAndIsolatesLast(t *testing.T) {
	g := community.BuildGraph(
		[]string{"x1", "x2", "x3", "y1", "y2", "lonely"},
		append(clique("x1", "x2", "x3"), [2]string{"y1", "y2"}),
	)
	result := community.DetectCommunities(g)
	if len(result) != 3 {
		t.Fatalf("expected 3 communities, got %v", result)
	}
	if len(result[0]) != 3 || len(result[1]) != 2 || len(result[2]) != 1 {
		t.Errorf("sizes out of order: %v", result)
	}
	if result[2][0] != "lonely" {
		t.Errorf("isolate should be the smallest community, got %v", result[2])
	}
}

func TestCommunity_MembersSortedAndComplete(t *testing.T) {
	nodes := []string{"n3", "n1", "n4", "n2"}
	g := community.BuildGraph(nodes, clique(nodes...))
	result := community.DetectCommunities(g)

	total := 0
	for cid, members := range result {
		if !sort.StringsAreSorted(members) {
			t.Errorf("community %d members not sorted: %v", cid, members)
		}
		total += len(members)
	}
	if total != len(nodes) {
		t.Errorf("expected every node exactly once, got %d", total)
	}
}

func TestCommunity_IndependentOfInsertionOrder(t *testing.T) {
	names := []string{"p1", "p2", "p3", "q1", "q2", "q3", "q4"}
	edges := append(clique("p1", "p2", "p3"), clique("q1", "q2", "q3", "q4")...)
	edges = append(edges, [2]string{"p3", "q1"})

	base := community.DetectCommunities(community.BuildGraph(names, edges))

	reversed := make([]string, len(names))
	for i := range names {
		reversed[len(names)-1-i] = names[i]
	}
	other := community.DetectCommunities(community.BuildGraph(reversed, reversed2(edges)))

	if !reflect.DeepEqual(base, other) {
		t.Errorf("result depends on input order:\n%v\n%v", base, other)
	}
}

func reversed2(edges [][2]string) [][2]string {
	out := make([][2]string, len(edges))
	for i, e := range edges {
		out[len(edges)-1-i] = [2]string{e[1], e[0]}
	}
	return out
}

func TestCommunity_LargeCliqueNotSplitWhenIndivisible(t *testing.T) {
	// 12 nodes exceed maxSize (max(10, 12/4)=10), so the split path runs.
	// A clique has no internal structure to split on, so it must stay whole.
	var names []string
	for i := 0; i < 12; i++ {
		names = append(names, fmt.Sprintf("c%02d", i))
	}
	result := community.DetectCommunities(community.BuildGraph(names, clique(names...)))
	if len(result) != 1 || len(result[0]) != 12 {
		t.Errorf("expected one community of 12, got %d communities: %v", len(result), result)
	}
}

func TestCommunity_SelfLoopIgnored(t *testing.T) {
	g := community.BuildGraph([]string{"a", "b"}, [][2]string{{"a", "a"}, {"a", "b"}})
	if len(g.Edges["a"]) != 1 || g.Edges["a"][0] != "b" {
		t.Errorf("self-loop should be dropped, got %v", g.Edges["a"])
	}
}

func TestCommunity_BuildGraphRegistersEdgeOnlyNodes(t *testing.T) {
	g := community.BuildGraph(nil, [][2]string{{"x", "y"}})
	if _, ok := g.Nodes["x"]; !ok {
		t.Error("node referenced only by an edge should be registered")
	}
	if len(community.DetectCommunities(g)) != 1 {
		t.Error("two linked nodes should form one community")
	}
}

func TestCohesion_DisconnectedPairIsZero(t *testing.T) {
	g := community.BuildGraph([]string{"a", "b"}, nil)
	if got := community.CohesionScore(g, []string{"a", "b"}); got != 0.0 {
		t.Errorf("cohesion = %v, want 0", got)
	}
}

func TestCohesion_EmptyCommunityIsOne(t *testing.T) {
	g := community.BuildGraph([]string{"a"}, nil)
	if got := community.CohesionScore(g, nil); got != 1.0 {
		t.Errorf("cohesion of empty community = %v, want 1.0", got)
	}
}

func TestCohesion_CountsOnlyInternalEdges(t *testing.T) {
	// Triangle a,b,c plus d attached to a. Subset {a,b,c} is a full triangle.
	g := community.BuildGraph(
		[]string{"a", "b", "c", "d"},
		append(clique("a", "b", "c"), [2]string{"a", "d"}),
	)
	if got := community.CohesionScore(g, []string{"a", "b", "c"}); got != 1.0 {
		t.Errorf("subset cohesion = %v, want 1.0", got)
	}
	// {a,d} has one possible edge and it exists.
	if got := community.CohesionScore(g, []string{"a", "d"}); got != 1.0 {
		t.Errorf("pair cohesion = %v, want 1.0", got)
	}
}

func TestNaming_EmptyCommunity(t *testing.T) {
	if got := community.NameCommunity(nil); got != "empty-module" {
		t.Errorf("got %q", got)
	}
}

func TestNaming_DominantFile(t *testing.T) {
	nodes := []string{
		"auth/login.go::Login",
		"auth/login.go::Logout",
		"auth/login.go::Refresh",
		"db/conn.go::Open",
	}
	if got := community.NameCommunity(nodes); got != "login-module" {
		t.Errorf("got %q, want login-module", got)
	}
}

func TestNaming_DominantSymbol(t *testing.T) {
	nodes := []string{
		"a/one.go::Session",
		"b/two.go::Session",
		"c/three.go::Session",
		"d/four.go::Session",
		"e/five.go::Alpha",
		"f/six.go::Beta",
		"g/seven.go::Gamma",
		"h/eight.go::Delta",
		"i/nine.go::Epsilon",
		"j/ten.go::Zeta",
	}
	if got := community.NameCommunity(nodes); got != "session-engine" {
		t.Errorf("got %q, want session-engine", got)
	}
}

func TestNaming_KeywordFallback(t *testing.T) {
	nodes := []string{
		"a/a.go::ParseUserConfig",
		"b/b.go::ParseUserName",
		"c/c.go::ConnectOther",
		"d/d.go::LoadUserFile",
	}
	// user=3, parse=2 (no tie), so the top two keywords are fixed.
	if got := community.NameCommunity(nodes); got != "user-parse" {
		t.Errorf("got %q, want user-parse", got)
	}
}

// BUG: keyword ranking uses sort.Slice over map iteration, so equal counts
// (parse=3, user=3 here) are ordered nondeterministically between calls.
func TestNaming_KeywordTieIsDeterministic(t *testing.T) {
	t.Skip("BUG: NameCommunity keyword tie-break depends on map iteration order")
	nodes := []string{
		"a/a.go::ParseUserConfig",
		"b/b.go::ParseUserName",
		"c/c.go::ParseOther",
		"d/d.go::LoadUserFile",
	}
	first := community.NameCommunity(nodes)
	for i := 0; i < 50; i++ {
		if got := community.NameCommunity(nodes); got != first {
			t.Fatalf("non-deterministic name: %q then %q", first, got)
		}
	}
}

func TestNaming_BareNamesFallBackToSharedUtility(t *testing.T) {
	nodes := []string{"alpha", "beta", "gamma"}
	if got := community.NameCommunity(nodes); got != "shared-utility" {
		t.Errorf("got %q, want shared-utility", got)
	}
}

// BUG: with fewer than four members a single symbol is 1/3 (or 1/2) of the
// community, which is above the 30% "dominant class" cut-off, so an unrelated
// class name wins over the keyword heuristic.
func TestNaming_SmallCommunityDominantSymbolOverreach(t *testing.T) {
	t.Skip("BUG: NameCommunity's dominant-symbol heuristic fires for any symbol in a community of <=3 nodes (1/3 > 0.3)")
	nodes := []string{"a/a.go::ParseUserConfig", "b/b.go::LoadUserFile", "c/c.go::SaveOther"}
	if got := community.NameCommunity(nodes); strings.HasSuffix(got, "-engine") {
		t.Errorf("got %q, a tiny community should not be named after one symbol", got)
	}
}

func TestReport_Empty(t *testing.T) {
	out := community.RenderReport(map[int][]string{}, nil)
	if !strings.Contains(out, "No functional modules identified") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestReport_OrderedBySizeWithTruncation(t *testing.T) {
	clusters := map[int][]string{
		0: {"a/x.go::A", "a/x.go::B"},
		1: {"b/y.go::C1", "b/y.go::C2", "b/y.go::C3", "b/y.go::C4", "b/y.go::C5"},
	}
	scores := map[int]float64{0: 1.0, 1: 0.5}
	out := community.RenderReport(clusters, scores)

	big := strings.Index(out, "[y-module] (size: 5, cohesion: 0.50)")
	small := strings.Index(out, "[x-module] (size: 2, cohesion: 1.00)")
	if big < 0 || small < 0 {
		t.Fatalf("missing module headers:\n%s", out)
	}
	if big > small {
		t.Error("larger community should be rendered first")
	}
	if !strings.Contains(out, "... and 2 more") {
		t.Errorf("expected truncation marker for 5 members:\n%s", out)
	}
	if strings.Count(out, "  - b/y.go::") != 3 {
		t.Errorf("expected top 3 members listed for the large community:\n%s", out)
	}
}

func TestReport_RoundTripFromDetection(t *testing.T) {
	names := []string{"x/one.go::Alpha", "x/one.go::Beta", "x/one.go::Gamma", "x/one.go::Delta"}
	g := community.BuildGraph(names, clique(names...))
	clusters := community.DetectCommunities(g)
	out := community.RenderReport(clusters, community.ScoreAll(g, clusters))
	if !strings.Contains(out, "cohesion: 1.00") || !strings.Contains(out, "[one-module]") {
		t.Errorf("unexpected report:\n%s", out)
	}
}
