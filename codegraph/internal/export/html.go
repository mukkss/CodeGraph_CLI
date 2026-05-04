package export

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"strings"
)

// MaxNodesForViz is the maximum number of nodes the HTML visualization supports.
const MaxNodesForViz = 5000

// WriteHTML generates a self-contained interactive HTML file using vis.js.
// Direct translation of Python's to_html().
//
// Returns an error if the graph exceeds MaxNodesForViz nodes.
func WriteHTML(nodes []VisNode, edges []VisEdge, legend []LegendEntry, communities map[int][]string, outputPath string) error {
	if len(nodes) > MaxNodesForViz {
		return fmt.Errorf("graph has %d nodes — too large for HTML visualization (max %d). Use --format json instead", len(nodes), MaxNodesForViz)
	}

	// Build vis.js-compatible node objects
	type visJSNode struct {
		ID            string         `json:"id"`
		Label         string         `json:"label"`
		Color         map[string]any `json:"color"`
		Size          float64        `json:"size"`
		Font          map[string]any `json:"font"`
		Title         string         `json:"title"`
		Community     int            `json:"community"`
		CommunityName string         `json:"community_name"`
		SourceFile    string         `json:"source_file"`
		FileType      string         `json:"file_type"`
		Degree        int            `json:"degree"`
	}

	jsNodes := make([]visJSNode, len(nodes))
	for i, n := range nodes {
		jsNodes[i] = visJSNode{
			ID:    n.ID,
			Label: n.Label,
			Color: map[string]any{
				"background": n.Color,
				"border":     n.Color,
				"highlight":  map[string]any{"background": "#ffffff", "border": n.Color},
			},
			Size:          n.Size,
			Font:          map[string]any{"size": n.FontSize, "color": "#ffffff"},
			Title:         n.Title,
			Community:     n.Community,
			CommunityName: n.CommunityName,
			SourceFile:    n.FilePath,
			FileType:      n.Kind,
			Degree:        n.Degree,
		}
	}

	type visJSEdge struct {
		From  string         `json:"from"`
		To    string         `json:"to"`
		Title string         `json:"title"`
		Dashes bool          `json:"dashes"`
		Width float64        `json:"width"`
		Color map[string]any `json:"color"`
	}

	jsEdges := make([]visJSEdge, len(edges))
	for i, e := range edges {
		jsEdges[i] = visJSEdge{
			From:   e.From,
			To:     e.To,
			Title:  e.Title,
			Dashes: e.Dashes,
			Width:  e.Width,
			Color:  map[string]any{"opacity": e.Opacity},
		}
	}

	type jsLegendEntry struct {
		CID   int    `json:"cid"`
		Color string `json:"color"`
		Label string `json:"label"`
		Count int    `json:"count"`
	}
	jsLegend := make([]jsLegendEntry, len(legend))
	for i, l := range legend {
		jsLegend[i] = jsLegendEntry{CID: l.CID, Color: l.Color, Label: l.Label, Count: l.Count}
	}

	nodesJSON, err := jsSafeJSON(jsNodes)
	if err != nil {
		return err
	}
	edgesJSON, err := jsSafeJSON(jsEdges)
	if err != nil {
		return err
	}
	legendJSON, err := jsSafeJSON(jsLegend)
	if err != nil {
		return err
	}

	stats := fmt.Sprintf("%d nodes &middot; %d edges &middot; %d communities",
		len(nodes), len(edges), len(communities))

	title := sanitizeLabel(outputPath)

	data := struct {
		Title      string
		Stats      template.HTML
		NodesJSON  template.JS
		EdgesJSON  template.JS
		LegendJSON template.JS
	}{
		Title:      title,
		Stats:      template.HTML(stats),
		NodesJSON:  template.JS(nodesJSON),
		EdgesJSON:  template.JS(edgesJSON),
		LegendJSON: template.JS(legendJSON),
	}

	tmpl, err := template.New("graph").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("html template parse error: %w", err)
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return tmpl.Execute(f, data)
}

// jsSafeJSON marshals v to JSON and replaces </ with <\/ to prevent script tag breakout.
// Identical to Python's _js_safe() function.
func jsSafeJSON(v any) (string, error) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // Disable Go's default \u003c escaping to match Python reference
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	
	s := strings.TrimSuffix(b.String(), "\n") // Encode adds a newline
	return strings.ReplaceAll(s, "</", `<\/`), nil
}

// htmlTemplate is the full self-contained HTML page with embedded vis.js, CSS, and JS.
// It is a direct translation of the Python reference's _html_styles() + _html_script() + to_html().
const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>CodeGraph - {{.Title}}</title>
<script src="https://unpkg.com/vis-network/standalone/umd/vis-network.min.js"></script>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { background: #0f0f1a; color: #e0e0e0; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; display: flex; height: 100vh; overflow: hidden; }
  #graph { flex: 1; }
  #sidebar { width: 280px; background: #1a1a2e; border-left: 1px solid #2a2a4e; display: flex; flex-direction: column; overflow: hidden; }
  #search-wrap { padding: 12px; border-bottom: 1px solid #2a2a4e; }
  #search { width: 100%; background: #0f0f1a; border: 1px solid #3a3a5e; color: #e0e0e0; padding: 7px 10px; border-radius: 6px; font-size: 13px; outline: none; }
  #search:focus { border-color: #4E79A7; }
  #search-results { max-height: 140px; overflow-y: auto; padding: 4px 12px; border-bottom: 1px solid #2a2a4e; display: none; }
  .search-item { padding: 4px 6px; cursor: pointer; border-radius: 4px; font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .search-item:hover { background: #2a2a4e; }
  #info-panel { padding: 14px; border-bottom: 1px solid #2a2a4e; min-height: 140px; }
  #info-panel h3 { font-size: 13px; color: #aaa; margin-bottom: 8px; text-transform: uppercase; letter-spacing: 0.05em; }
  #info-content { font-size: 13px; color: #ccc; line-height: 1.6; }
  #info-content .field { margin-bottom: 5px; }
  #info-content .field b { color: #e0e0e0; }
  #info-content .empty { color: #555; font-style: italic; }
  .neighbor-link { display: block; padding: 2px 6px; margin: 2px 0; border-radius: 3px; cursor: pointer; font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; border-left: 3px solid #333; }
  .neighbor-link:hover { background: #2a2a4e; }
  #neighbors-list { max-height: 160px; overflow-y: auto; margin-top: 4px; }
  #legend-wrap { flex: 1; overflow-y: auto; padding: 12px; }
  #legend-wrap h3 { font-size: 13px; color: #aaa; margin-bottom: 10px; text-transform: uppercase; letter-spacing: 0.05em; }
  .legend-item { display: flex; align-items: center; gap: 8px; padding: 4px 0; cursor: pointer; border-radius: 4px; font-size: 12px; }
  .legend-item:hover { background: #2a2a4e; padding-left: 4px; }
  .legend-item.dimmed { opacity: 0.35; }
  .legend-dot { width: 12px; height: 12px; border-radius: 50%; flex-shrink: 0; }
  .legend-label { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .legend-count { color: #666; font-size: 11px; }
  #stats { padding: 10px 14px; border-top: 1px solid #2a2a4e; font-size: 11px; color: #555; }
  #legend-controls { display: flex; gap: 6px; margin-bottom: 8px; }
  #legend-controls button { flex: 1; background: #0f0f1a; border: 1px solid #3a3a5e; color: #aaa; padding: 4px 0; border-radius: 4px; font-size: 11px; cursor: pointer; }
  #legend-controls button:hover { border-color: #4E79A7; color: #e0e0e0; }
</style>
</head>
<body>
<div id="graph"></div>
<div id="sidebar">
  <div id="search-wrap">
    <input id="search" type="text" placeholder="Search nodes..." autocomplete="off">
    <div id="search-results"></div>
  </div>
  <div id="info-panel">
    <h3>Node Info</h3>
    <div id="info-content"><span class="empty">Click a node to inspect it</span></div>
  </div>
  <div id="legend-wrap">
    <h3>Communities</h3>
    <div id="legend-controls">
      <button onclick="toggleAllCommunities(false)">Show All</button>
      <button onclick="toggleAllCommunities(true)">Hide All</button>
    </div>
    <div id="legend"></div>
  </div>
  <div id="stats">{{.Stats}}</div>
</div>
<script>
const RAW_NODES = {{.NodesJSON}};
const RAW_EDGES = {{.EdgesJSON}};
const LEGEND = {{.LegendJSON}};

function esc(s) {
  return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;').replace(/'/g,'&#39;');
}

const nodesDS = new vis.DataSet(RAW_NODES.map(n => ({
  id: n.id, label: n.label, color: n.color, size: n.size,
  font: n.font, title: n.title,
  _community: n.community, _community_name: n.community_name,
  _source_file: n.source_file, _file_type: n.file_type, _degree: n.degree,
})));

const edgesDS = new vis.DataSet(RAW_EDGES.map((e, i) => ({
  id: i, from: e.from, to: e.to,
  title: e.title,
  dashes: e.dashes,
  width: e.width,
  color: e.color,
  arrows: { to: { enabled: true, scaleFactor: 0.5 } },
})));

const container = document.getElementById('graph');
const network = new vis.Network(container, { nodes: nodesDS, edges: edgesDS }, {
  physics: {
    enabled: true,
    solver: 'forceAtlas2Based',
    forceAtlas2Based: {
      gravitationalConstant: -60,
      centralGravity: 0.005,
      springLength: 120,
      springConstant: 0.08,
      damping: 0.4,
      avoidOverlap: 0.8,
    },
    stabilization: { iterations: 200, fit: true },
  },
  interaction: {
    hover: true,
    tooltipDelay: 100,
    hideEdgesOnDrag: true,
    navigationButtons: false,
    keyboard: false,
  },
  nodes: { shape: 'dot', borderWidth: 1.5 },
  edges: { smooth: { type: 'continuous', roundness: 0.2 }, selectionWidth: 3 },
});

network.once('stabilizationIterationsDone', () => {
  network.setOptions({ physics: { enabled: false } });
});

function showInfo(nodeId) {
  const n = nodesDS.get(nodeId);
  if (!n) return;
  const neighborIds = network.getConnectedNodes(nodeId);
  const neighborItems = neighborIds.map(nid => {
    const nb = nodesDS.get(nid);
    const color = nb ? nb.color.background : '#555';
    return '<span class="neighbor-link" style="border-left-color:' + esc(color) + '" onclick="focusNode(' + JSON.stringify(nid) + ')">' + esc(nb ? nb.label : nid) + '</span>';
  }).join('');
  document.getElementById('info-content').innerHTML =
    '<div class="field"><b>' + esc(n.label) + '</b></div>' +
    '<div class="field">Type: ' + esc(n._file_type || 'unknown') + '</div>' +
    '<div class="field">Community: ' + esc(n._community_name) + '</div>' +
    '<div class="field">Source: ' + esc(n._source_file || '-') + '</div>' +
    '<div class="field">Degree: ' + n._degree + '</div>' +
    (neighborIds.length ? '<div class="field" style="margin-top:8px;color:#aaa;font-size:11px">Neighbors (' + neighborIds.length + ')</div><div id="neighbors-list">' + neighborItems + '</div>' : '');
}

function focusNode(nodeId) {
  network.focus(nodeId, { scale: 1.4, animation: true });
  network.selectNodes([nodeId]);
  showInfo(nodeId);
}

let hoveredNodeId = null;
network.on('hoverNode', params => { hoveredNodeId = params.node; container.style.cursor = 'pointer'; });
network.on('blurNode', () => { hoveredNodeId = null; container.style.cursor = 'default'; });
container.addEventListener('click', () => {
  if (hoveredNodeId !== null) { showInfo(hoveredNodeId); network.selectNodes([hoveredNodeId]); }
});
network.on('click', params => {
  if (params.nodes.length > 0) {
    showInfo(params.nodes[0]);
  } else if (hoveredNodeId === null) {
    document.getElementById('info-content').innerHTML = '<span class="empty">Click a node to inspect it</span>';
  }
});

const searchInput = document.getElementById('search');
const searchResults = document.getElementById('search-results');
searchInput.addEventListener('input', () => {
  const q = searchInput.value.toLowerCase().trim();
  searchResults.innerHTML = '';
  if (!q) { searchResults.style.display = 'none'; return; }
  const matches = RAW_NODES.filter(n => n.label.toLowerCase().includes(q)).slice(0, 20);
  if (!matches.length) { searchResults.style.display = 'none'; return; }
  searchResults.style.display = 'block';
  matches.forEach(n => {
    const el = document.createElement('div');
    el.className = 'search-item';
    el.textContent = n.label;
    el.style.borderLeft = '3px solid ' + n.color.background;
    el.style.paddingLeft = '8px';
    el.onclick = () => {
      network.focus(n.id, { scale: 1.5, animation: true });
      network.selectNodes([n.id]);
      showInfo(n.id);
      searchResults.style.display = 'none';
      searchInput.value = '';
    };
    searchResults.appendChild(el);
  });
});
document.addEventListener('click', e => {
  if (!searchResults.contains(e.target) && e.target !== searchInput)
    searchResults.style.display = 'none';
});

const hiddenCommunities = new Set();

function toggleAllCommunities(hide) {
  document.querySelectorAll('.legend-item').forEach(item => {
    hide ? item.classList.add('dimmed') : item.classList.remove('dimmed');
  });
  LEGEND.forEach(c => {
    if (hide) hiddenCommunities.add(c.cid); else hiddenCommunities.delete(c.cid);
  });
  const updates = RAW_NODES.map(n => ({ id: n.id, hidden: hide }));
  nodesDS.update(updates);
}

const legendEl = document.getElementById('legend');
LEGEND.forEach(c => {
  const item = document.createElement('div');
  item.className = 'legend-item';
  item.innerHTML = '<div class="legend-dot" style="background:' + c.color + '"></div><span class="legend-label">' + c.label + '</span><span class="legend-count">' + c.count + '</span>';
  item.onclick = () => {
    if (hiddenCommunities.has(c.cid)) {
      hiddenCommunities.delete(c.cid);
      item.classList.remove('dimmed');
    } else {
      hiddenCommunities.add(c.cid);
      item.classList.add('dimmed');
    }
    const updates = RAW_NODES.filter(n => n.community === c.cid).map(n => ({ id: n.id, hidden: hiddenCommunities.has(c.cid) }));
    nodesDS.update(updates);
  };
  legendEl.appendChild(item);
});
</script>
</body>
</html>`
