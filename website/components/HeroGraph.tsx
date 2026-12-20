// Decorative call graph for the hero. Four clusters use the same community
// colors as the `codegraph export --format svg` output. Motion is defined in
// globals.css and only applies when the user has not asked for reduced motion.

const CLUSTERS = [
  { color: "#4E79A7", cx: 130, cy: 110 },
  { color: "#F28E2B", cx: 330, cy: 90 },
  { color: "#E15759", cx: 120, cy: 290 },
  { color: "#59A14F", cx: 340, cy: 280 },
];

// Node offsets from each cluster centre.
const OFFSETS = [
  [-52, -30],
  [0, -48],
  [50, -18],
  [-26, 34],
  [30, 40],
];

const nodes = CLUSTERS.flatMap((cluster, ci) =>
  OFFSETS.map(([dx, dy], ni) => ({
    key: `${ci}-${ni}`,
    x: cluster.cx + dx,
    y: cluster.cy + dy,
    color: cluster.color,
  })),
);

// Edges as index pairs into `nodes`: mostly inside a cluster, a few between clusters.
const EDGES: [number, number][] = [
  [0, 1], [1, 2], [2, 3], [3, 4], [4, 0], [0, 3],
  [5, 6], [6, 7], [7, 8], [8, 9], [5, 8],
  [10, 11], [11, 12], [12, 13], [13, 14], [10, 13],
  [15, 16], [16, 17], [17, 18], [18, 19], [15, 18],
  [1, 6], [4, 11], [7, 16], [12, 17], [3, 14],
];

export default function HeroGraph() {
  return (
    <svg
      viewBox="0 0 460 380"
      role="img"
      aria-label="Diagram of a call graph with four clusters of functions and calls between them"
      className="h-auto w-full"
    >
      <rect x="0" y="0" width="460" height="380" rx="12" fill="var(--surface)" stroke="var(--line)" />
      {EDGES.map(([a, b], i) => (
        <line
          key={`e-${i}`}
          className="graph-edge"
          x1={nodes[a].x}
          y1={nodes[a].y}
          x2={nodes[b].x}
          y2={nodes[b].y}
          stroke="var(--muted)"
          strokeOpacity={0.45}
          strokeWidth={1}
        />
      ))}
      {nodes.map((n) => (
        <circle
          key={n.key}
          className="graph-node"
          cx={n.x}
          cy={n.y}
          r={7}
          fill={n.color}
          stroke="var(--surface)"
          strokeWidth={2}
        />
      ))}
    </svg>
  );
}
