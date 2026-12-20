# Token Efficiency Evaluation

Comparison: raw tokens across all relevant files vs CodeGraph compressed summary.
A positive reduction means CodeGraph sent fewer tokens than reading files directly.

| Repo | Task | Raw Tokens (all relevant files) | Graph Tokens (summary) | Reduction % |
| --- | --- | --- | --- | --- |
| fastapi | explain fastapi/applications.py::FastAPI | 97494 | 1384 | 98.58% |
| fastapi | explain fastapi/routing.py::APIRouter | 95046 | 891 | 99.06% |
| fastapi | FastAPI application | 97494 | 1374 | 98.59% |
| fastapi | APIRoute routing | 54511 | 1077 | 98.02% |
| fastapi | Depends injection | 17067 | 1215 | 92.88% |
| gin | explain gin.go::Engine | 21810 | 1539 | 92.94% |
| gin | explain routergroup.go::RouterGroup | 17600 | 1178 | 93.31% |
| gin | Engine ServeHTTP | 8530 | 733 | 91.41% |
| gin | Context request | 11609 | 427 | 96.32% |
| gin | node tree | 15092 | 573 | 96.20% |
